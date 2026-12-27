// Entry point: read jobs from stdin, one per line, and exit with a status code.
//
//   cat jobs.txt | node src/index.mjs
//
// The logger is drained before the process exits, so a batch run never loses its
// last entries. Exit code 0 = all jobs succeeded, 1 = some failed, 2 = crashed.

import { createInterface } from 'node:readline';
import { makeLogger, run } from './worker.mjs';

const log = makeLogger();
let code = 0;
try {
  const failed = await run(log, createInterface({ input: process.stdin, crlfDelay: Infinity }));
  code = failed > 0 ? 1 : 0;
} catch (err) {
  log.error('worker crashed', { error: String(err) });
  code = 2;
} finally {
  await log.shutdown(); // flush and drain; bounded by shutdown_timeout_ms
}
process.exitCode = code;
