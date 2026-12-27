//! Protocol buffers generated from the OpenTelemetry protos (build.rs).
//!
//! prost emits one Rust module per proto package, so the module tree below
//! mirrors `opentelemetry.proto.*` and each leaf includes its generated file.

pub mod opentelemetry {
    pub mod proto {
        pub mod common {
            pub mod v1 {
                tonic::include_proto!("opentelemetry.proto.common.v1");
            }
        }
        pub mod resource {
            pub mod v1 {
                tonic::include_proto!("opentelemetry.proto.resource.v1");
            }
        }
        pub mod logs {
            pub mod v1 {
                tonic::include_proto!("opentelemetry.proto.logs.v1");
            }
        }
        pub mod collector {
            pub mod logs {
                pub mod v1 {
                    tonic::include_proto!("opentelemetry.proto.collector.logs.v1");
                }
            }
        }
    }
}

pub use opentelemetry::proto::collector::logs::v1::{
    logs_service_client::LogsServiceClient, logs_service_server::LogsService,
    logs_service_server::LogsServiceServer, ExportLogsServiceRequest, ExportLogsServiceResponse,
};
pub use opentelemetry::proto::logs::v1::{LogRecord, ResourceLogs, ScopeLogs, SeverityNumber};

#[cfg(test)]
mod tests {
    use super::*;
    use prost::Message;

    /// The collector decodes by field number and wire type, so a drifted tag
    /// fails every export ("wrong wireType ... for field SeverityText") even
    /// though client and in-process test server agree. Pin the wire bytes.
    #[test]
    fn log_record_field_numbers_match_the_otlp_spec() {
        // severity_number = 2 (varint): tag 0x10.
        let rec = LogRecord {
            severity_number: 9,
            ..Default::default()
        };
        assert_eq!(rec.encode_to_vec(), vec![0x10, 0x09]);

        // severity_text = 3 (length-delimited): tag 0x1a.
        let rec = LogRecord {
            severity_text: "x".into(),
            ..Default::default()
        };
        assert_eq!(rec.encode_to_vec(), vec![0x1a, 0x01, b'x']);

        // observed_time_unix_nano = 11 (fixed64): tag (11 << 3) | 1 = 0x59.
        let rec = LogRecord {
            observed_time_unix_nano: 1,
            ..Default::default()
        };
        assert_eq!(rec.encode_to_vec(), vec![0x59, 1, 0, 0, 0, 0, 0, 0, 0]);
    }
}
