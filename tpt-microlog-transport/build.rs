//! Compiles the OpenTelemetry protos used by the gRPC transport.

fn main() -> Result<(), Box<dyn std::error::Error>> {
    // `tonic-build` shells out to `protoc`. Runners (and users' machines) often
    // lack it, so fall back to the bundled binary unless `PROTOC` is already set.
    if std::env::var_os("PROTOC").is_none() {
        std::env::set_var("PROTOC", protoc_bin_vendored::protoc_bin_path()?);
    }
    let protos = [
        "proto/opentelemetry/proto/common/v1/common.proto",
        "proto/opentelemetry/proto/resource/v1/resource.proto",
        "proto/opentelemetry/proto/logs/v1/logs.proto",
        "proto/opentelemetry/proto/collector/logs/v1/logs_service.proto",
    ];
    tonic_build::configure()
        .build_server(true)
        .build_client(true)
        .compile_protos(&protos, &["proto/"])?;
    println!("cargo:rerun-if-changed=proto/");
    Ok(())
}
