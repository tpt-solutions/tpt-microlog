// Job-processing logic, kept free of process setup so tests can call it directly.
//
// `makeLogger()` builds one MicroLog from the environment (see .env.example).
// `processJob()` is where your work goes: every log call inside it carries the
// job's `job_id` and `request_id`.

import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { randomUUID } from 'node:crypto';
import { initSync, MicroLog } from 'tpt-microlog';

// The WASM module must be initialised once before the first MicroLog exists.
const require = createRequire(import.meta.url);
initSync({ module: readFileSync(require.resolve('tpt-microlog/dist/tpt_log_wasm_bg.wasm')) });

// Example validation: job ids are letters, digits, '-' and '_'.
const JOB_ID = /^[A-Za-z0-9_-]+$/;

// The WASM logger has no console backend: without an endpoint it is a no-op.
// For local runs, write JSON lines to stderr instead (stdout stays free for results).
class ConsoleLogger {
  info(message, fields) {
    this.#write('INFO', message, fields);
  }
  warn(message, fields) {
    this.#write('WARN', message, fields);
  }
  error(message, fields) {
    this.#write('ERROR', message, fields);
  }
  #write(level, message, fields = {}) {
    process.stderr.write(JSON.stringify({ time: new Date().toISOString(), level, message, ...fields }) + '\n');
  }
  async flush() {
    return 0;
  }
  async shutdown() {
    return 0;
  }
}

export function makeLogger(overrides = {}) {
  const endpoint = overrides.endpoint ?? process.env.TPT_LOG_ENDPOINT;
  if (!endpoint) return new ConsoleLogger();
  return new MicroLog({
    endpoint,
    backend: 'custom',
    apiKey: process.env.TPT_LOG_API_KEY,
    service: process.env.TPT_LOG_SERVICE ?? 'my-worker',
    minLevel: process.env.TPT_LOG_MIN_LEVEL ?? 'INFO',
    redactKeys: ['authorization', 'password', 'token'],
    onError: (kind, message) => console.error(`[tpt-microlog:${kind}]`, message),
    ...overrides,
  });
}

/** Process one job. Returns true on success, false on failure. */
export function processJob(log, job) {
  const jobId = job.trim();
  const requestId = randomUUID().slice(0, 12);
  log.info('job started', { job_id: jobId, request_id: requestId });
  try {
    // --- your work goes here ---
    if (!JOB_ID.test(jobId)) {
      throw new Error(`invalid job id: ${JSON.stringify(jobId)}`);
    }
    log.info('job finished', { job_id: jobId, request_id: requestId });
    return true;
  } catch (err) {
    // Keep going: one bad job must not stop the batch.
    log.error('job failed', { job_id: jobId, request_id: requestId, error: String(err) });
    return false;
  }
}

/** Process every non-blank line of an (async) iterable. Returns the failure count. */
export async function run(log, lines) {
  let failed = 0;
  for await (const line of lines) {
    if (line.trim() && !processJob(log, line)) failed += 1;
  }
  return failed;
}
