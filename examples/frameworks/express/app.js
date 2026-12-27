// tpt-microlog with Express: access logs, request ids and error logging.
//
// `createApp(log)` takes the logger so tests (and your own bootstrap) control it.
// The middleware
//   * gives each request an id (honoring an incoming `x-request-id`),
//   * continues an incoming W3C `traceparent` (or starts one) and echoes it back,
//     adding `trace_id` to every entry it writes,
//   * logs one line when the response finishes, and
//   * logs unhandled errors from the error handler.
//
// Tested with node:test against a real listening server (see app.test.js).

import { randomUUID, randomBytes } from 'node:crypto';
import express from 'express';

const TRACEPARENT = /^00-([0-9a-f]{32})-([0-9a-f]{16})-([0-9a-f]{2})$/;

function nextTrace(header) {
  const m = TRACEPARENT.exec(String(header ?? '').trim());
  const traceId = m && !/^0+$/.test(m[1]) ? m[1] : randomBytes(16).toString('hex');
  const spanId = randomBytes(8).toString('hex');
  return { traceId, spanId, traceparent: `00-${traceId}-${spanId}-01` };
}

export function createApp(log) {
  const app = express();

  app.use((req, res, next) => {
    const started = process.hrtime.bigint();
    const requestId = req.get('x-request-id') ?? randomUUID().slice(0, 12);
    const trace = nextTrace(req.get('traceparent'));
    req.log = (level, message, fields = {}) =>
      log.logWithLevel(level, message, {
        request_id: requestId,
        trace_id: trace.traceId,
        span_id: trace.spanId,
        ...fields,
      });
    res.set('x-request-id', requestId);
    res.set('traceparent', trace.traceparent);
    res.on('finish', () => {
      req.log('INFO', 'request', {
        method: req.method,
        path: req.path,
        status: res.statusCode,
        ms: Number(process.hrtime.bigint() - started) / 1e6,
      });
    });
    next();
  });

  app.get('/hello/:name', (req, res) => {
    req.log('INFO', 'greeting', { name: req.params.name });
    res.json({ hello: req.params.name });
  });

  app.get('/boom', () => {
    throw new Error('something broke');
  });

  // Four arguments: Express recognises this as the error handler.
  app.use((err, req, res, _next) => {
    req.log('ERROR', 'unhandled exception', { error: String(err), stack: err.stack });
    res.status(500).json({ error: 'internal error' });
  });

  return app;
}
