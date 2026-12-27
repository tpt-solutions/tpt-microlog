// Runs once when the Next.js server starts (see https://nextjs.org/docs/app/guides/instrumentation).
// Next does not hook SIGTERM for the logger, so buffered entries are delivered by the
// logger's own flush timer (flushInterval). For a guaranteed drain on shutdown, call
// `getLogger().shutdown()` from your process manager's stop hook.

export async function register() {
  if (process.env.NEXT_RUNTIME === 'nodejs') {
    const { log } = await import('./lib/logger.js');
    log.info('service starting', { framework: 'nextjs' });
  }
}
