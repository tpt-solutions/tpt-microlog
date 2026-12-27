import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import test from 'node:test';
import { initSync, MicroLog } from 'tpt-microlog';
import { createApp } from './app.js';

const require = createRequire(import.meta.url);
initSync({ module: readFileSync(require.resolve('tpt-microlog/dist/tpt_log_wasm_bg.wasm')) });

// The logger posts its batches with fetch: capture them instead of sending.
const batches = [];
const realFetch = globalThis.fetch;
globalThis.fetch = async (request) => {
  batches.push(JSON.parse(await request.text()));
  return new Response(null, { status: 200 });
};
test.after(() => {
  globalThis.fetch = realFetch;
});

const TRACE = '4bf92f3577b34da6a3ce929d0e0e4736';

async function withServer(fn) {
  const log = new MicroLog({ endpoint: 'http://logs.invalid/v1', batchSize: 1000, flushInterval: 60 });
  const server = createApp(log).listen(0);
  const base = `http://127.0.0.1:${server.address().port}`;
  try {
    await fn(base, async () => {
      await log.flush();
      return batches.flatMap((b) => b.entries);
    });
  } finally {
    server.close();
    log.dispose();
  }
}

test('requests are logged with ids and trace correlation', async () => {
  await withServer(async (base, entries) => {
    const res = await realFetch(`${base}/hello/ada`, {
      headers: { 'x-request-id': 'req-7', traceparent: `00-${TRACE}-00f067aa0ba902b7-01` },
    });
    assert.equal(res.status, 200);
    assert.deepEqual(await res.json(), { hello: 'ada' });
    assert.equal(res.headers.get('x-request-id'), 'req-7');
    assert.match(res.headers.get('traceparent'), new RegExp(`^00-${TRACE}-[0-9a-f]{16}-01$`));

    const all = await entries();
    const access = all.find((e) => e.message === 'request' && e.metadata.path === '/hello/ada');
    const greeting = all.find((e) => e.message === 'greeting');
    assert.equal(access.metadata.status, 200);
    assert.equal(access.metadata.request_id, 'req-7');
    assert.equal(greeting.metadata.trace_id, TRACE);
    assert.equal(greeting.metadata.span_id, access.metadata.span_id);
  });
});

test('unhandled errors are logged and answered with a 500', async () => {
  await withServer(async (base, entries) => {
    const res = await realFetch(`${base}/boom`);
    assert.equal(res.status, 500);
    const all = await entries();
    const err = all.find((e) => e.message === 'unhandled exception');
    assert.equal(err.level, 'ERROR');
    assert.match(err.metadata.error, /something broke/);
    assert.ok(all.some((e) => e.message === 'request' && e.metadata.status === 500));
  });
});
