import assert from 'node:assert/strict';
import test from 'node:test';
import { makeLogger, processJob, run } from '../src/worker.mjs';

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

function captureLogger() {
  return makeLogger({
    endpoint: 'https://logs.invalid/v1',
    batchSize: 1000,
    flushInterval: 60,
  });
}

test('a successful job logs start and finish with its job_id', async () => {
  batches.length = 0;
  const log = captureLogger();
  try {
    assert.equal(processJob(log, 'invoice-42'), true);
    await log.flush();
    const messages = batches
      .flatMap((b) => b.entries)
      .filter((e) => e.metadata.job_id === 'invoice-42')
      .map((e) => e.message);
    assert.deepEqual(messages, ['job started', 'job finished']);
  } finally {
    log.dispose();
  }
});

test('a failed job is logged at ERROR and the batch continues', async () => {
  batches.length = 0;
  const log = captureLogger();
  try {
    const failed = await run(log, ['ok-1', '   ', 'bad job!', 'ok-2']);
    assert.equal(failed, 1, 'blank lines are skipped, the invalid id counts once');
    await log.flush();
    const entries = batches.flatMap((b) => b.entries);
    const err = entries.find((e) => e.message === 'job failed');
    assert.equal(err.level, 'ERROR');
    assert.match(err.metadata.error, /invalid job id/);
    assert.ok(entries.some((e) => e.message === 'job finished' && e.metadata.job_id === 'ok-2'));
  } finally {
    log.dispose();
  }
});
