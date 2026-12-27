import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import test from 'node:test';
import { initSync, MicroLog } from 'tpt-microlog';
import { handleRequest } from '../src/app.js';

// Node stands in for the Worker runtime: load the same WASM bytes the Worker bundles.
const require = createRequire(import.meta.url);
initSync({ module: readFileSync(require.resolve('tpt-microlog/dist/tpt_log_wasm_bg.wasm')) });

// Capture delivered batches instead of sending them.
const batches = [];
const realFetch = globalThis.fetch;
globalThis.fetch = async (request) => {
  batches.push(JSON.parse(await request.text()));
  return new Response(null, { status: 200 });
};
test.after(() => {
  globalThis.fetch = realFetch;
});

// A fake ExecutionContext that records waitUntil() promises, as the runtime does.
function makeCtx() {
  const pending = [];
  return {
    pending,
    waitUntil(promise) {
      pending.push(promise);
    },
  };
}

async function call(request, log) {
  const ctx = makeCtx();
  const response = await handleRequest(request, log, ctx);
  await Promise.all(ctx.pending);
  return response;
}

function newLog() {
  return new MicroLog({ endpoint: 'https://logs.invalid/v1', batchSize: 1000, flushInterval: 60 });
}

test('requests are logged with ids and returned with x-request-id', async () => {
  batches.length = 0;
  const log = newLog();
  try {
    const res = await call(
      new Request('https://worker.test/hello/ada', { headers: { 'x-request-id': 'req-9' } }),
      log,
    );
    assert.equal(res.status, 200);
    assert.deepEqual(await res.json(), { hello: 'ada' });
    assert.equal(res.headers.get('x-request-id'), 'req-9');

    await log.flush();
    const entries = batches.flatMap((b) => b.entries);
    const access = entries.find((e) => e.message === 'request');
    assert.equal(access.level, 'INFO');
    assert.equal(access.metadata.request_id, 'req-9');
    assert.equal(access.metadata.path, '/hello/ada');
    assert.equal(access.metadata.status, 200);
    assert.equal(access.metadata.method, 'GET');
  } finally {
    log.dispose();
  }
});

test('unhandled errors are logged at ERROR and answered with a 500', async () => {
  batches.length = 0;
  const log = newLog();
  try {
    const res = await call(new Request('https://worker.test/boom'), log);
    assert.equal(res.status, 500);
    assert.deepEqual(await res.json(), { error: 'internal error' });

    await log.flush();
    const entries = batches.flatMap((b) => b.entries);
    const err = entries.find((e) => e.message === 'unhandled exception');
    assert.equal(err.level, 'ERROR');
    assert.match(err.metadata.error, /something broke/);
    assert.ok(entries.some((e) => e.message === 'request' && e.metadata.status === 500));
  } finally {
    log.dispose();
  }
});

test('every request registers a waitUntil so logs are delivered before the isolate sleeps', async () => {
  const log = newLog();
  try {
    const ctx = makeCtx();
    await handleRequest(new Request('https://worker.test/hello/x'), log, ctx);
    assert.equal(ctx.pending.length, 1, 'one flush promise per request');
  } finally {
    log.dispose();
  }
});
