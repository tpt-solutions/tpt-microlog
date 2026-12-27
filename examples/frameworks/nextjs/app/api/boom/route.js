// GET /api/boom — always throws, to show how unhandled errors are logged and answered.
import { withRequestLog } from '../../../lib/logger.js';

export const runtime = 'nodejs';

export const GET = withRequestLog(async () => {
  throw new Error('something broke');
});
