use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode};
use tower::ServiceExt;
use tpt_microlog_core::{Config, LogLevel, LogType, MicroLog};
use tpt_microlog_axum_example::app;

fn logger() -> (Arc<MicroLog>, Arc<tpt_microlog_core::transport::SpyTransport>) {
    let (log, spy) = MicroLog::with_spy(Config {
        wal_enabled: false,
        batch_size: 1,
        flush_interval_ms: 20,
        ..Config::default()
    });
    (Arc::new(log), spy)
}

const TRACE: &str = "4bf92f3577b34da6a3ce929d0e0e4736";

#[tokio::test]
async fn requests_are_logged_with_ids_and_trace_correlation() {
    let (log, spy) = logger();
    let response = app(log.clone())
        .oneshot(
            Request::builder()
                .uri("/hello/ada")
                .header("x-request-id", "req-11")
                .header("traceparent", format!("00-{TRACE}-00f067aa0ba902b7-01"))
                .body(Body::empty())
                .unwrap(),
        )
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::OK);
    assert_eq!(response.headers()["x-request-id"], "req-11");
    assert!(response.headers()["traceparent"]
        .to_str()
        .unwrap()
        .starts_with(&format!("00-{TRACE}-")));

    assert!(log.flush());
    let entries = spy.entries();
    let greeting = entries.iter().find(|e| e.message == "greeting").unwrap();
    let access = entries.iter().find(|e| e.message == "request").unwrap();
    assert_eq!(greeting.metadata["trace_id"], TRACE);
    assert_eq!(greeting.metadata["span_id"], access.metadata["span_id"]);
    assert_eq!(access.metadata["request_id"], "req-11");
    assert_eq!(access.metadata["status"], 200);

    // The request span is recorded and chained to the incoming parent.
    let span = entries
        .iter()
        .find(|e| e.log_type == LogType::Trace)
        .unwrap();
    assert_eq!(span.metadata["span"]["parent_span_id"], "00f067aa0ba902b7");
}

#[tokio::test]
async fn server_errors_are_logged_at_error() {
    let (log, spy) = logger();
    let response = app(log.clone())
        .oneshot(Request::builder().uri("/boom").body(Body::empty()).unwrap())
        .await
        .unwrap();
    assert_eq!(response.status(), StatusCode::INTERNAL_SERVER_ERROR);
    assert!(log.flush());
    let entries = spy.entries();
    assert!(entries
        .iter()
        .any(|e| e.message == "unhandled exception" && e.level == LogLevel::Error));
    assert!(entries
        .iter()
        .any(|e| e.message == "request" && e.level == LogLevel::Error));
}
