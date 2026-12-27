//! tpt-microlog with Axum: an access-log middleware with request ids and
//! W3C trace correlation.
//!
//! Async tasks migrate between threads, so the thread-local span of
//! `tpt_microlog_core::trace::start_span` is the wrong tool here. The middleware
//! instead builds a [`TraceContext`] per request, stores it in the request
//! extensions, and handlers log through [`RequestCtx::log`], which stamps
//! `request_id`, `trace_id` and `span_id` explicitly.

use std::sync::Arc;
use std::time::Instant;

use axum::extract::{Path, Request, State};
use axum::http::{HeaderValue, StatusCode};
use axum::middleware::{self, Next};
use axum::response::{IntoResponse, Response};
use axum::routing::get;
use axum::{Extension, Json, Router};
use serde_json::{json, Value};
use tpt_microlog_core::trace::TraceContext;
use tpt_microlog_core::{LogLevel, MicroLog};

#[derive(Clone)]
pub struct AppState {
    pub log: Arc<MicroLog>,
}

/// Per-request identity, inserted by [`access_log`].
#[derive(Clone)]
pub struct RequestCtx {
    pub request_id: String,
    pub trace: TraceContext,
}

impl RequestCtx {
    /// Log with the request's ids attached.
    pub fn log(&self, log: &MicroLog, level: LogLevel, message: &str, fields: &[(&str, Value)]) {
        let mut meta: Vec<(&str, Value)> = vec![
            ("request_id", json!(self.request_id)),
            ("trace_id", json!(self.trace.trace_id)),
            ("span_id", json!(self.trace.span_id)),
        ];
        meta.extend(fields.iter().cloned());
        log.log_with(level, message, meta);
    }
}

fn new_request_id() -> String {
    // The trace context generator doubles as a cheap random id source.
    TraceContext::new_root().span_id[..12].to_string()
}

/// Owned copy of a header value. A helper function rather than a closure over
/// `&Request`: a live reference to the request (whose body is not `Sync`) held
/// across an `.await` would make the middleware future non-`Send`.
fn header_value(req: &Request, name: &str) -> Option<String> {
    req.headers()
        .get(name)
        .and_then(|v| v.to_str().ok())
        .map(str::to_string)
}

pub async fn access_log(State(state): State<AppState>, mut req: Request, next: Next) -> Response {
    let started = Instant::now();
    let request_id = header_value(&req, "x-request-id").unwrap_or_else(new_request_id);
    let parent = header_value(&req, "traceparent").and_then(|h| TraceContext::parse_traceparent(&h));
    let trace = parent
        .as_ref()
        .map_or_else(TraceContext::new_root, TraceContext::child);
    let (method, path) = (req.method().to_string(), req.uri().path().to_string());
    let ctx = RequestCtx {
        request_id: request_id.clone(),
        trace: trace.clone(),
    };
    req.extensions_mut().insert(ctx.clone());

    let mut response = next.run(req).await;

    let status = response.status().as_u16();
    let elapsed = started.elapsed();
    let level = if status >= 500 {
        LogLevel::Error
    } else {
        LogLevel::Info
    };
    ctx.log(
        &state.log,
        level,
        "request",
        &[
            ("method", json!(method)),
            ("path", json!(path)),
            ("status", json!(status)),
            ("ms", json!(elapsed.as_secs_f64() * 1000.0)),
        ],
    );
    state.log.span(
        format!("{method} {path}"),
        trace.trace_id.clone(),
        trace.span_id.clone(),
        parent.map(|p| p.span_id),
        elapsed.as_micros() as u64,
    );
    let headers = response.headers_mut();
    if let Ok(v) = HeaderValue::from_str(&request_id) {
        headers.insert("x-request-id", v);
    }
    if let Ok(v) = HeaderValue::from_str(&trace.to_traceparent()) {
        headers.insert("traceparent", v);
    }
    response
}

async fn hello(
    State(state): State<AppState>,
    Extension(ctx): Extension<RequestCtx>,
    Path(name): Path<String>,
) -> Json<Value> {
    ctx.log(
        &state.log,
        LogLevel::Info,
        "greeting",
        &[("name", json!(name))],
    );
    Json(json!({ "hello": name }))
}

async fn boom(
    State(state): State<AppState>,
    Extension(ctx): Extension<RequestCtx>,
) -> impl IntoResponse {
    ctx.log(
        &state.log,
        LogLevel::Error,
        "unhandled exception",
        &[("error", json!("something broke"))],
    );
    (StatusCode::INTERNAL_SERVER_ERROR, "internal error")
}

pub fn app(log: Arc<MicroLog>) -> Router {
    let state = AppState { log };
    // Provide the state first: a `from_fn_with_state` layer needs a `Router<()>`
    // whose handlers are already bound to `AppState`.
    Router::new()
        .route("/hello/{name}", get(hello))
        .route("/boom", get(boom))
        .with_state(state.clone())
        .layer(middleware::from_fn_with_state(state, access_log))
}
