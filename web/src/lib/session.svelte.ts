// Who is logged in. Kept in memory only, so a page reload logs you out.

import type { User } from './api.ts';

export const session = $state<{ user: User | null }>({ user: null });
