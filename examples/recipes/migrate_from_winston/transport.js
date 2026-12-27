// Recipe: migrate from winston by adding one transport: no call-site edits.
//
//   import winston from 'winston';
//   import { MicroLogTransport } from './transport.js';
//
//   const logger = winston.createLogger({
//     level: 'info',
//     transports: [new winston.transports.Console(), new MicroLogTransport({ log })],
//   });
//   logger.info('order placed', { orderId: 7 });   // existing calls keep working
//
// winston's npm levels map to tpt-microlog levels; every field of the log
// object except `level`/`message` becomes metadata, and `error` objects are
// flattened to message/stack (winston passes them through `splat`/`errors`).

import winston from 'winston';

const LEVELS = {
  error: 'ERROR',
  warn: 'WARN',
  info: 'INFO',
  http: 'INFO',
  verbose: 'DEBUG',
  debug: 'DEBUG',
  silly: 'TRACE',
};

const SKIP = new Set(['level', 'message', 'splat', 'timestamp']);

export class MicroLogTransport extends winston.Transport {
  /**
   * @param {{ log: import('tpt-microlog').MicroLog, level?: string }} opts
   */
  constructor({ log, ...rest }) {
    super(rest);
    this.microlog = log; // not `this.log`: that is winston's required method
  }

  log(info, callback) {
    // winston's contract: emit 'logged' once the entry is handled.
    setImmediate(() => this.emit('logged', info));
    const metadata = {};
    for (const [key, value] of Object.entries(info)) {
      if (SKIP.has(key)) continue;
      metadata[key] = value instanceof Error ? { message: value.message, stack: value.stack } : value;
    }
    if (info.timestamp !== undefined) metadata.source_timestamp = info.timestamp;
    this.microlog.logWithLevel(LEVELS[info.level] ?? 'INFO', String(info.message), metadata);
    callback();
  }

  close() {
    // The logger is shared and owned by the application: flush, never shut it down.
    return this.microlog.flush();
  }
}
