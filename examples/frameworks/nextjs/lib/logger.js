// Server-side logger for the Next.js app: one MicroLog per process, plus a
// request context so every line written while handling a request carries its id.
//
// Route handlers must run on the Node.js runtime (the default for route handlers
// and what `export const runtime = 'nodejs'` selects), because the logger is WASM
// initialised from the package's .wasm file. next.config.mjs lists `tpt-microlog`
// in `serverExternalPackages` so Next loads it from node_modules unbundled.

import { AsyncLocalStorage } from 'node:async_hooks';
import { randomUUID } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { initSync, MicroLog } from 'tpt-microlog';

const require = createRequire(import.meta.url);
let wasmReady = false;
function ensureWasm() {
  if (wasmReady) return;
  initSync({ module: readFileSync(require.resolve('tpt-microlog/dist/tpt_log_wasm_bg.wasm')) });
  wasmReady = true;
}

// Survives hot reloading in `next dev`, which would otherwise create a logger per reload.
const cache = globalThis;

// Creates a MicroLog after making sure the WASM module is initialised.
export function newLogger(options) {
  ensureWasm();
  return new MicroLog(options);
}

export function getLogger() {
  if (!cache.__tptMicroLog) {
    cache.__tptMicroLog = newLogger({
      endpoint: process.env.LOG_ENDPOINT, // omit for a no-op logger
      service: 'nextjs-demo',
      batchSize: 100,
      flushInterval: 2,
      redactKeys: ['authorization', 'cookie'],
      onError: (kind, message) => console.error(`[tpt-microlog:${kind}]`, message),
    });
  }
  return cache.__tptMicroLog;
}

// Replace the process logger (used by the tests to capture batches).
export function configureLogger(log) {
  cache.__tptMicroLog?.dispose?.();
  cache.__tptMicroLog = log;
}

// Fields set for the request currently being handled (request_id, ...).
const requestContext = new AsyncLocalStorage();

function write(level, message, fields = {}) {
  return getLogger().logWithLevel(level, message, { ...requestContext.getStore(), ...fields });
}

export const log = {
  info: (message, fields) => write('INFO', message, fields),
  warn: (message, fields) => write('WARN', message, fields),
  error: (message, fields) => write('ERROR', message, fields),
};

/**
 * Wraps a route handler: gives the request an id (honoring `x-request-id`), logs
 * one access line when it finishes, and turns unhandled errors into logged 500s.
 *
 *   export const GET = withRequestLog(async (request, { params }) => { ... });
 */
export function withRequestLog(handler) {
  return (request, context) => {
    const url = new URL(request.url);
    const requestId = request.headers.get('x-request-id') ?? randomUUID().slice(0, 12);
    const started = performance.now();

    return requestContext.run({ request_id: requestId }, async () => {
      let response;
      try {
        response = await handler(request, context);
      } catch (err) {
        log.error('unhandled exception', { error: String(err), stack: err?.stack });
        response = Response.json({ error: 'internal error' }, { status: 500 });
      }
      log.info('request', {
        method: request.method,
        path: url.pathname,
        status: response.status,
        ms: Math.round((performance.now() - started) * 100) / 100,
      });
      response.headers.set('x-request-id', requestId);
      return response;
    });
  };
}
