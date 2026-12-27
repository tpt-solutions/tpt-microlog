//! Standard (RFC 4648 §4) base64 with `=` padding.
//!
//! Only what the crate needs: encode any byte slice, and decode canonical
//! input (correct length, padding only at the end, zero trailing bits).

use std::fmt;

const ALPHABET: &[u8; 64] = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
const PAD: u8 = b'=';

/// Encode bytes as padded standard base64.
pub fn encode(input: impl AsRef<[u8]>) -> String {
    let input = input.as_ref();
    let mut out = String::with_capacity(input.len().div_ceil(3) * 4);
    for chunk in input.chunks(3) {
        let b = [
            chunk[0],
            *chunk.get(1).unwrap_or(&0),
            *chunk.get(2).unwrap_or(&0),
        ];
        let n = (u32::from(b[0]) << 16) | (u32::from(b[1]) << 8) | u32::from(b[2]);
        let symbols = [
            (n >> 18) & 0x3f,
            (n >> 12) & 0x3f,
            (n >> 6) & 0x3f,
            n & 0x3f,
        ];
        // How many of the four symbols carry data for this chunk length.
        let used = chunk.len() + 1;
        for (i, s) in symbols.iter().enumerate() {
            if i < used {
                out.push(char::from(ALPHABET[*s as usize]));
            } else {
                out.push(char::from(PAD));
            }
        }
    }
    out
}

/// Error returned by [`decode`] for malformed input.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct DecodeError;

impl fmt::Display for DecodeError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("invalid base64")
    }
}

impl std::error::Error for DecodeError {}

fn symbol(c: u8) -> Option<u32> {
    match c {
        b'A'..=b'Z' => Some(u32::from(c - b'A')),
        b'a'..=b'z' => Some(u32::from(c - b'a') + 26),
        b'0'..=b'9' => Some(u32::from(c - b'0') + 52),
        b'+' => Some(62),
        b'/' => Some(63),
        _ => None,
    }
}

/// Decode padded standard base64.
pub fn decode(input: &str) -> Result<Vec<u8>, DecodeError> {
    let bytes = input.as_bytes();
    if bytes.len() % 4 != 0 {
        return Err(DecodeError);
    }
    let mut out = Vec::with_capacity(bytes.len() / 4 * 3);
    let groups = bytes.chunks(4).count();
    for (gi, group) in bytes.chunks(4).enumerate() {
        let last = gi + 1 == groups;
        let pad = group.iter().rev().take_while(|&&c| c == PAD).count();
        if pad > 2 || (pad > 0 && !last) {
            return Err(DecodeError);
        }
        let mut n: u32 = 0;
        for &c in &group[..4 - pad] {
            n = (n << 6) | symbol(c).ok_or(DecodeError)?;
        }
        // Bits left over after the output bytes are whole bytes are padding;
        // canonical encodings set them to zero.
        let spare_bits = [0u32, 2, 4][pad];
        if n & ((1 << spare_bits) - 1) != 0 {
            return Err(DecodeError);
        }
        let n = n << (6 * pad as u32);
        let full = [(n >> 16) as u8, (n >> 8) as u8, n as u8];
        out.extend_from_slice(&full[..3 - pad]);
    }
    Ok(out)
}

#[cfg(test)]
mod tests {
    use super::*;

    // RFC 4648 §10 test vectors.
    #[test]
    fn rfc_vectors_round_trip() {
        let cases = [
            ("", ""),
            ("f", "Zg=="),
            ("fo", "Zm8="),
            ("foo", "Zm9v"),
            ("foob", "Zm9vYg=="),
            ("fooba", "Zm9vYmE="),
            ("foobar", "Zm9vYmFy"),
        ];
        for (plain, enc) in cases {
            assert_eq!(encode(plain), enc);
            assert_eq!(decode(enc).unwrap(), plain.as_bytes());
        }
    }

    #[test]
    fn binary_round_trip() {
        let data: Vec<u8> = (0..=255u8).collect();
        assert_eq!(decode(&encode(&data)).unwrap(), data);
    }

    #[test]
    fn rejects_malformed_input() {
        assert!(decode("Zg=").is_err()); // bad length
        assert!(decode("Z!==").is_err()); // bad symbol
        assert!(decode("Zg==Zg==").is_err()); // padding mid-stream
        assert!(decode("Zh==").is_err()); // non-zero trailing bits
        assert!(decode("====").is_err());
    }
}
