// GET /api/hello/:name — a logged route. Every line written here carries the request id.
import { log, withRequestLog } from '../../../../lib/logger.js';

export const runtime = 'nodejs';

export const GET = withRequestLog(async (_request, { params }) => {
  const { name } = await params; // a Promise in Next 15+, a plain object before; `await` covers both
  log.info('greeting', { name });
  return Response.json({ hello: name });
});
