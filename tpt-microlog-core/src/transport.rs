use crate::CompressedBatch;

/// Errors that can arise while delivering a compressed batch to a backend.
#[derive(Debug)]
pub enum TransportError {
    /// Transport failed but may succeed on retry (network down, 5xx, timeout).
    Transient(String),
    /// Backend asked us to slow down (HTTP 408/425/429). Retried like a
    /// transient failure, but honors the server's `Retry-After` hint when
    /// present.
    RateLimited {
        message: String,
        /// Server-requested delay in milliseconds (`Retry-After`).
        retry_after_ms: Option<u64>,
    },
    /// Transport failed permanently (4xx auth, bad payload). Do not retry.
    Permanent(String),
    /// Configuration error (invalid URL, missing credentials).
    Config(String),
    /// Local I/O error (WAL write, file transport).
    Io(std::io::Error),
    /// Backend rejected the payload with an unexpected status.
    Rejected(String),
}

impl std::fmt::Display for TransportError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            TransportError::Transient(m) => write!(f, "transient transport failure: {m}"),
            TransportError::RateLimited { message, .. } => write!(f, "rate limited: {message}"),
            TransportError::Permanent(m) => write!(f, "permanent transport failure: {m}"),
            TransportError::Config(m) => write!(f, "configuration error: {m}"),
            TransportError::Io(e) => write!(f, "io error: {e}"),
            TransportError::Rejected(m) => write!(f, "backend rejected payload: {m}"),
        }
    }
}

impl std::error::Error for TransportError {}

impl From<std::io::Error> for TransportError {
    fn from(e: std::io::Error) -> Self {
        TransportError::Io(e)
    }
}

/// A pluggable destination for compressed log batches.
///
/// Implementations are expected to be `Send + Sync`. The blocking contract
/// keeps the internal pipeline thread-based (no async runtime required), which
/// matches the resource-constrained design (spec §2, §4.2).
pub trait Transport: Send + Sync {
    /// Deliver one compressed batch. `Ok(())` frees the batch from memory;
    /// `Err` sends it to the WAL for guaranteed delivery (spec §4.2).
    fn send(&self, batch: &CompressedBatch) -> Result<(), TransportError>;

    /// Human-readable backend name for diagnostics.
    fn name(&self) -> &str {
        "transport"
    }
}

/// Transport that discards everything — used when no backend is configured.
#[derive(Default)]
pub struct NullTransport;

impl Transport for NullTransport {
    fn send(&self, _batch: &CompressedBatch) -> Result<(), TransportError> {
        Ok(())
    }

    fn name(&self) -> &str {
        "none"
    }
}

/// A transport spy that records delivered payloads (used by tests and the
/// FFI "survey" mode).
#[derive(Debug, Default)]
pub struct SpyTransport {
    pub(crate) delivered: std::sync::Mutex<Vec<crate::batch::CompressedBatchPayload>>,
}

impl SpyTransport {
    /// Snapshot of recorded payloads.
    pub fn snapshot(&self) -> Vec<crate::batch::CompressedBatchPayload> {
        self.delivered.lock().unwrap().clone()
    }

    /// Decoded entries across all recorded payloads.
    pub fn entries(&self) -> Vec<crate::LogEntry> {
        let mut out = Vec::new();
        for payload in self.snapshot() {
            out.extend(payload.decode_entries().unwrap_or_default());
        }
        out
    }
}

impl Transport for SpyTransport {
    fn send(&self, batch: &CompressedBatch) -> Result<(), TransportError> {
        self.delivered.lock().unwrap().push(batch.payload.clone());
        Ok(())
    }

    fn name(&self) -> &str {
        "spy"
    }
}
