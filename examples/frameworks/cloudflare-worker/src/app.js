// Request handling for the Worker, kept free of Workers-only imports so it can
// be tested under Node (see test/app.test.js).
//
// `handleRequest(request, log, ctx)` is what the Worker calls for every request:
//   * the logger is passed in (one per isolate in production),
//   * each request gets an id (honoring an incoming `x-request-id`),
//   * one access line is logged per request, and unhandled errors are logged at ERROR,
//   * `ctx.waitUntil(log.flush())` keeps the isolate alive until the batch is sent.
// Timers do not run between requests in a Worker, so flushing per request is required.

export async function handleRequest(request, log, ctx) {
  const url = new URL(request.url);
  const requestId = request.headers.get('x-request-id') ?? crypto.randomUUID().slice(0, 12);
  const started = Date.now();
  let response;

  try {
    response = await route(request, url);
  } catch (err) {
    log.error('unhandled exception', {
      request_id: requestId,
      path: url.pathname,
      error: String(err),
      stack: err?.stack,
    });
    response = Response.json({ error: 'internal error' }, { status: 500 });
  }

  // One access line per request, whatever the outcome.
  log.info('request', {
    request_id: requestId,
    method: request.method,
    path: url.pathname,
    status: response.status,
    colo: request.cf?.colo,
    ms: Date.now() - started,
  });

  response.headers.set('x-request-id', requestId);
  ctx.waitUntil(log.flush());
  return response;
}

async function route(request, url) {
  if (request.method === 'GET' && url.pathname.startsWith('/hello/')) {
    const name = decodeURIComponent(url.pathname.slice('/hello/'.length));
    return Response.json({ hello: name });
  }
  if (request.method === 'GET' && url.pathname === '/boom') {
    throw new Error('something broke');
  }
  return new Response('not found', { status: 404 });
}
