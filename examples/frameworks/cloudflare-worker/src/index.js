// Cloudflare Worker entry point: initialise the WASM module once per isolate,
// create one logger per isolate, and hand every request to handleRequest().
//
//   npm install && npx wrangler dev        (local)
//   npx wrangler secret put LOG_API_KEY    (production, if the endpoint needs one)
//   npx wrangler deploy
//
// Workers import `.wasm` as a pre-compiled WebAssembly.Module, so initialisation is
// synchronous. Wrangler bundles the import from node_modules/tpt-microlog.

import { initSync, MicroLog } from 'tpt-microlog';
import wasmModule from 'tpt-microlog/dist/tpt_log_wasm_bg.wasm';
import { handleRequest } from './app.js';

initSync({ module: wasmModule });

let log;
function logger(env) {
  // flushInterval is irrelevant here: timers do not run between requests, so
  // handleRequest() flushes explicitly through ctx.waitUntil().
  log ??= new MicroLog({
    endpoint: env.LOG_ENDPOINT,
    backend: env.LOG_BACKEND ?? 'custom',
    apiKey: env.LOG_API_KEY, // a Worker secret: safe here, never ship it to browsers
    service: 'edge-worker',
    batchSize: 100,
    redactKeys: ['authorization', 'cookie'],
    onError: (kind, message) => console.error(`[tpt-microlog:${kind}]`, message),
  });
  return log;
}

export default {
  fetch(request, env, ctx) {
    return handleRequest(request, logger(env), ctx);
  },
};
