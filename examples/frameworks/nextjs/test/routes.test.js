import assert from 'node:assert/strict';
import test from 'node:test';
import { configureLogger, getLogger, newLogger } from '../lib/logger.js';
import * as hello from '../app/api/hello/[name]/route.js';
import * as boom from '../app/api/boom/route.js';

// Capture delivered batches instead of sending them.
const batches = [];
const realFetch = globalThis.fetch;
globalThis.fetch = async (request) => {
  batches.push(JSON.parse(await request.text()));
  return new Response(null, { status: 200 });
};
test.after(() => {
  globalThis.fetch = realFetch;
  getLogger().dispose(); // stop the flush timer so the test process can exit
});

// Route handlers get Next's context object; params is a Promise in Next 15+.
const ctx = (params) => ({ params: Promise.resolve(params) });

async function withCapturedLogs(fn) {
  batches.length = 0;
  configureLogger(newLogger({ endpoint: 'https://logs.invalid/v1', batchSize: 1000, flushInterval: 60 }));
  await fn();
  await getLogger().flush();
  return batches.flatMap((b) => b.entries);
}

test('a route answers and logs with the request id', async () => {
  const entries = await withCapturedLogs(async () => {
    const res = await hello.GET(
      new Request('http://localhost/api/hello/ada', { headers: { 'x-request-id': 'req-4' } }),
      ctx({ name: 'ada' }),
    );
    assert.equal(res.status, 200);
    assert.deepEqual(await res.json(), { hello: 'ada' });
    assert.equal(res.headers.get('x-request-id'), 'req-4');
  });

  const greeting = entries.find((e) => e.message === 'greeting');
  const access = entries.find((e) => e.message === 'request');
  assert.equal(greeting.metadata.request_id, 'req-4', 'fields set inside the handler carry the id');
  assert.equal(greeting.metadata.name, 'ada');
  assert.equal(access.level, 'INFO');
  assert.equal(access.metadata.status, 200);
  assert.equal(access.metadata.path, '/api/hello/ada');
  assert.equal(access.metadata.method, 'GET');
});

test('a generated request id is used when the caller sends none', async () => {
  const entries = await withCapturedLogs(async () => {
    const res = await hello.GET(new Request('http://localhost/api/hello/bob'), ctx({ name: 'bob' }));
    assert.match(res.headers.get('x-request-id'), /^[0-9a-f-]{12}$/);
  });
  const access = entries.find((e) => e.message === 'request');
  assert.equal(access.metadata.request_id.length, 12);
});

test('unhandled errors are logged at ERROR and answered with a 500', async () => {
  const entries = await withCapturedLogs(async () => {
    const res = await boom.GET(new Request('http://localhost/api/boom', { headers: { 'x-request-id': 'req-5' } }), ctx({}));
    assert.equal(res.status, 500);
    assert.deepEqual(await res.json(), { error: 'internal error' });
    assert.equal(res.headers.get('x-request-id'), 'req-5');
  });

  const err = entries.find((e) => e.message === 'unhandled exception');
  assert.equal(err.level, 'ERROR');
  assert.match(err.metadata.error, /something broke/);
  assert.equal(err.metadata.request_id, 'req-5');
  const access = entries.find((e) => e.message === 'request');
  assert.equal(access.metadata.status, 500);
});
