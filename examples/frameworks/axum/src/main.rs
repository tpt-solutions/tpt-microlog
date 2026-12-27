//! `cargo run` serves on :3000 and drains the logger on Ctrl+C.
//!
//! The backend comes from `tpt-log.toml` / `TPT_LOG_*`, for example
//! `TPT_LOG_BACKEND=console cargo run`.

use tpt_microlog_transport::Builder;
use tpt_microlog_axum_example::app;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let log = Builder::new().service("axum-demo").build_arc()?;
    let listener = tokio::net::TcpListener::bind("0.0.0.0:3000").await?;
    log.info("listening on :3000");

    axum::serve(listener, app(log.clone()))
        .with_graceful_shutdown(async {
            let _ = tokio::signal::ctrl_c().await;
        })
        .await?;

    log.shutdown(); // flush + drain before exit
    Ok(())
}
