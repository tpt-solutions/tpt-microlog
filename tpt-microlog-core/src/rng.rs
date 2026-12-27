//! Small non-cryptographic PRNG for jitter, sampling and identifiers.
//!
//! Each thread gets a SplitMix64 state seeded from the standard library's
//! per-process random keys, so values differ between runs and threads.
//! Use this only where unpredictability is not a security property (retry
//! jitter, probabilistic sampling, trace/span ids, WAL file-name suffixes).

use std::cell::Cell;
use std::collections::hash_map::RandomState;
use std::hash::{BuildHasher, Hasher};

thread_local! {
    static STATE: Cell<u64> = Cell::new(seed());
}

fn seed() -> u64 {
    let mut h = RandomState::new().build_hasher();
    h.write_u32(std::process::id());
    h.finish()
}

/// Next uniformly distributed `u64`.
pub fn next_u64() -> u64 {
    STATE.with(|s| {
        let x = s.get().wrapping_add(0x9E37_79B9_7F4A_7C15);
        s.set(x);
        let mut z = x;
        z = (z ^ (z >> 30)).wrapping_mul(0xBF58_476D_1CE4_E5B9);
        z = (z ^ (z >> 27)).wrapping_mul(0x94D0_49BB_1331_11EB);
        z ^ (z >> 31)
    })
}

/// Uniform `f64` in `[0.0, 1.0)`.
pub fn next_f64() -> f64 {
    (next_u64() >> 11) as f64 * (1.0 / (1u64 << 53) as f64)
}

/// Uniform `u64` in `lo..=hi`. Returns `lo` when `hi <= lo`.
pub fn range_inclusive(lo: u64, hi: u64) -> u64 {
    if hi <= lo {
        return lo;
    }
    let span = hi - lo;
    if span == u64::MAX {
        return next_u64();
    }
    lo + next_u64() % (span + 1)
}

/// Fill `buf` with random bytes.
pub fn fill_bytes(buf: &mut [u8]) {
    for chunk in buf.chunks_mut(8) {
        let bytes = next_u64().to_le_bytes();
        chunk.copy_from_slice(&bytes[..chunk.len()]);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn range_stays_in_bounds() {
        for _ in 0..1000 {
            let v = range_inclusive(5, 9);
            assert!((5..=9).contains(&v));
        }
        assert_eq!(range_inclusive(7, 7), 7);
        assert_eq!(range_inclusive(9, 3), 9);
    }

    #[test]
    fn f64_in_unit_interval() {
        for _ in 0..1000 {
            let v = next_f64();
            assert!((0.0..1.0).contains(&v));
        }
    }

    #[test]
    fn fill_bytes_is_not_all_zero() {
        let mut buf = [0u8; 13];
        fill_bytes(&mut buf);
        assert!(buf.iter().any(|b| *b != 0));
    }
}
