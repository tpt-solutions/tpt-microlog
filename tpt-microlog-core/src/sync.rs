//! Thin wrappers over `std::sync` locks with the ergonomics the crate was
//! written against: `lock()` / `read()` / `write()` return the guard directly.
//!
//! A poisoned lock (a panic while held) is recovered rather than propagated.
//! Every guarded value here is plain bookkeeping (queues, counters, handles),
//! so continuing with the last-written state is preferable to cascading panics
//! through the logging path.

use std::sync::{MutexGuard, PoisonError, RwLockReadGuard, RwLockWriteGuard};

/// A mutex whose `lock()` never returns a `Result`.
#[derive(Debug, Default)]
pub struct Mutex<T: ?Sized>(std::sync::Mutex<T>);

impl<T> Mutex<T> {
    /// Create a new mutex (usable in `static` items).
    pub const fn new(value: T) -> Self {
        Self(std::sync::Mutex::new(value))
    }
}

impl<T: ?Sized> Mutex<T> {
    /// Acquire the lock, blocking until it is available.
    pub fn lock(&self) -> MutexGuard<'_, T> {
        self.0.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

/// A read-write lock whose `read()` / `write()` never return a `Result`.
#[derive(Debug, Default)]
pub struct RwLock<T: ?Sized>(std::sync::RwLock<T>);

impl<T> RwLock<T> {
    /// Create a new lock (usable in `static` items).
    pub const fn new(value: T) -> Self {
        Self(std::sync::RwLock::new(value))
    }
}

impl<T: ?Sized> RwLock<T> {
    /// Acquire shared read access.
    pub fn read(&self) -> RwLockReadGuard<'_, T> {
        self.0.read().unwrap_or_else(PoisonError::into_inner)
    }

    /// Acquire exclusive write access.
    pub fn write(&self) -> RwLockWriteGuard<'_, T> {
        self.0.write().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn mutex_works_in_static_and_recovers_from_poison() {
        static M: Mutex<u32> = Mutex::new(1);
        *M.lock() += 1;
        assert_eq!(*M.lock(), 2);

        let m = std::sync::Arc::new(Mutex::new(0u32));
        let m2 = m.clone();
        let _ = std::thread::spawn(move || {
            let _g = m2.lock();
            panic!("poison it");
        })
        .join();
        *m.lock() = 7;
        assert_eq!(*m.lock(), 7);
    }

    #[test]
    fn rwlock_read_and_write() {
        static L: RwLock<Option<u8>> = RwLock::new(None);
        *L.write() = Some(3);
        assert_eq!(*L.read(), Some(3));
    }
}
