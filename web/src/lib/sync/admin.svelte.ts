import type { Locale } from '../types';
import * as api from './api';
import { session } from './session.svelte';

/**
 * Whether the signed-in account may read the administrator's overview.
 *
 * Asked of the server rather than decided here: only its -admin flag knows,
 * and any refusal or failure simply leaves the entry out. Not a security
 * boundary; the endpoint refuses on its own.
 *
 * The token that was granted is kept rather than a yes, so signing out or
 * changing account withdraws the entry without anybody having to clear it.
 */
const access = $state<{ token: string | null }>({ token: null });

export const isAdmin = (): boolean =>
  session.account !== null && session.account.token === access.token;

/** Asks once per account. A refusal is not kept, so the next opening asks again. */
export async function checkAdmin(locale: Locale): Promise<void> {
  const token = session.account?.token;
  if (token === undefined || token === access.token) {
    return;
  }
  try {
    await api.adminOverview(token, locale);
    access.token = token;
  } catch {
    // Not an administrator, or no connection: no entry either way.
  }
}
