import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import test from 'node:test';
import { initSync, MicroLog } from 'tpt-microlog';
import winston from 'winston';
import { MicroLogTransport } from './transport.js';

const require = createRequire(import.meta.url);
initSync({ module: readFileSync(require.resolve('tpt-microlog/dist/tpt_log_wasm_bg.wasm')) });

const batches = [];
const realFetch = globalThis.fetch;
globalThis.fetch = async (request) => {
  batches.push(JSON.parse(await request.text()));
  return new Response(null, { status: 200 });
};
test.after(() => {
  globalThis.fetch = realFetch;
});

test('existing winston calls arrive as structured entries', async () => {
  const log = new MicroLog({ endpoint: 'http://logs.invalid/v1', batchSize: 1000, flushInterval: 60, minLevel: 'TRACE' });
  const logger = winston.createLogger({
    level: 'silly',
    format: winston.format.combine(winston.format.errors({ stack: true }), winston.format.json()),
    transports: [new MicroLogTransport({ log })],
  });

  logger.info('order placed', { orderId: 7 });
  logger.warn('slow payment', { ms: 840 });
  logger.http('GET /health');
  logger.silly('very detailed');
  logger.error('charge failed', new Error('card declined'));
  logger.error({ message: 'object form', code: 'E_PAY' });

  await log.flush();
  const entries = batches.flatMap((b) => b.entries);
  const get = (m) => entries.find((e) => e.message === m);

  assert.equal(get('order placed').level, 'INFO');
  assert.equal(get('order placed').metadata.orderId, 7);
  assert.equal(get('slow payment').level, 'WARN');
  assert.equal(get('GET /health').level, 'INFO', 'http maps to INFO');
  assert.equal(get('very detailed').level, 'TRACE', 'silly maps to TRACE');
  assert.equal(get('object form').metadata.code, 'E_PAY');
  const failed = entries.find((e) => e.level === 'ERROR' && /card declined/.test(e.message + JSON.stringify(e.metadata)));
  assert.ok(failed, 'errors keep their message/stack');
  assert.ok(!('level' in get('order placed').metadata), 'level is not duplicated into metadata');
  log.dispose();
});
