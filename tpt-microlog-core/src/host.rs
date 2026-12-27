//! Machine hostname lookup, without an external crate.

/// The machine's hostname, or `None` if it cannot be determined.
#[cfg(unix)]
pub fn hostname() -> Option<String> {
    use std::ffi::{c_char, c_int, CStr};

    extern "C" {
        fn gethostname(name: *mut c_char, len: usize) -> c_int;
    }

    let mut buf = [0 as c_char; 256];
    // SAFETY: `buf` is valid for writes of `buf.len()` bytes, and we only read
    // from it after `gethostname` reports success. The buffer is NUL-terminated
    // on success per POSIX; the explicit terminator below guards against a
    // name that fills the buffer exactly.
    let rc = unsafe { gethostname(buf.as_mut_ptr(), buf.len()) };
    if rc != 0 {
        return None;
    }
    buf[buf.len() - 1] = 0;
    // SAFETY: the last byte was just set to NUL, so the string is terminated.
    let name = unsafe { CStr::from_ptr(buf.as_ptr()) };
    name.to_str()
        .ok()
        .filter(|s| !s.is_empty())
        .map(str::to_owned)
}

/// The machine's hostname, or `None` if it cannot be determined.
#[cfg(windows)]
pub fn hostname() -> Option<String> {
    std::env::var("COMPUTERNAME").ok().filter(|s| !s.is_empty())
}

/// The machine's hostname, or `None` if it cannot be determined.
#[cfg(not(any(unix, windows)))]
pub fn hostname() -> Option<String> {
    std::env::var("HOSTNAME").ok().filter(|s| !s.is_empty())
}

#[cfg(test)]
mod tests {
    #[test]
    fn hostname_is_non_empty_when_available() {
        // Many sandboxed environments hide the name, so only check the shape.
        if let Some(h) = super::hostname() {
            assert!(!h.is_empty());
            assert!(!h.contains('\0'));
        }
    }
}
