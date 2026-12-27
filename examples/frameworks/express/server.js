// Entry point: initialise WebAssembly, create the logger, serve, flush on exit.
//
//   npm install && LOG_ENDPOINT=https://logs.example.com/v1 npm start
//
// Build the package first (see ../../../tpt-microlog-wasm/README.md) so that
// `tpt-microlog/dist/` exists.

import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { initSync, MicroLog } from 'tpt-microlog';
import { createApp } from './app.js';

const require = createRequire(import.meta.url);
initSync({ module: readFileSync(require.resolve('tpt-microlog/dist/tpt_log_wasm_bg.wasm')) });

const log = new MicroLog({
  endpoint: process.env.LOG_ENDPOINT, // omit for a no-op logger
  service: 'express-demo',
  batchSize: 100,
  flushInterval: 2,
  redactKeys: ['authorization', 'cookie'],
  onError: (kind, message) => console.error(`[tpt-microlog:${kind}]`, message),
});

const server = createApp(log).listen(process.env.PORT ?? 3000, () =>
  log.info('listening', { port: server.address().port }),
);

// Drain the logger before the process goes away.
for (const signal of ['SIGINT', 'SIGTERM']) {
  process.on(signal, () => {
    server.close(async () => {
      await log.shutdown();
      process.exit(0);
    });
  });
}
