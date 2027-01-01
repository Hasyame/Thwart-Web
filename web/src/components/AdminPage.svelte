<script lang="ts">
  import type { Strings } from '../lib/i18n';
  import type { Locale } from '../lib/types';
  import { session } from '../lib/sync/session.svelte';
  import { ApiError, adminOverview, type AdminOverview } from '../lib/sync/api';

  /**
   * The administrator's overview, under Settings.
   *
   * Read-only by decision: counts at the top, then every account with its
   * pseudonym, when it joined, how many devices are signed in and when one was
   * last seen. The server decides who may read it (its -admin flag) and never
   * sends an address; this page only says what it was told. A refusal arrives
   * as `not_found`, the same as a route that does not exist.
   */

  interface Props {
    t: Strings;
    uiLocale: Locale;
  }

  // No back link of its own: it is reached from the account page, and the
  // app's own back button returns there.
  const { t, uiLocale }: Props = $props();

  type State =
    | { readonly kind: 'loading' }
    | { readonly kind: 'denied' }
    | { readonly kind: 'error'; readonly message: string }
    | { readonly kind: 'ready'; readonly overview: AdminOverview };

  let view = $state<State>({ kind: 'loading' });
  let reloads = $state(0);

  const token = $derived(
    session.status === 'signed-in' && session.account !== null ? session.account.token : null,
  );

  $effect(() => {
    void reloads;
    if (token === null) {
      return;
    }
    let cancelled = false;
    view = { kind: 'loading' };
    adminOverview(token, uiLocale)
      .then((overview) => {
        if (!cancelled) {
          view = { kind: 'ready', overview };
        }
      })
      .catch((cause: unknown) => {
        if (cancelled) {
          return;
        }
        if (cause instanceof ApiError && cause.code === 'not_found') {
          view = { kind: 'denied' };
        } else {
          const detail = cause instanceof ApiError ? t.accountError(cause.code) : '';
          view = { kind: 'error', message: detail === '' ? t.adminLoadError : `${t.adminLoadError} ${detail}` };
        }
      });
    return () => {
      cancelled = true;
    };
  });

  const number = $derived(new Intl.NumberFormat(uiLocale));
  const day = $derived(new Intl.DateTimeFormat(uiLocale, { dateStyle: 'medium' }));
  const moment = $derived(new Intl.DateTimeFormat(uiLocale, { dateStyle: 'medium', timeStyle: 'short' }));

  function figures(overview: AdminOverview): readonly { label: string; value: number }[] {
    const f = overview.figures;
    return [
      { label: t.adminAccounts, value: f.accounts },
      { label: t.adminActiveDay, value: f.activeDay },
      { label: t.adminActiveWeek, value: f.activeWeek },
      { label: t.adminActiveMonth, value: f.activeMonth },
      { label: t.adminNewWeek, value: f.newWeek },
      { label: t.adminNewMonth, value: f.newMonth },
      { label: t.adminDevices, value: f.devices },
      { label: t.adminUnconfirmed, value: f.unconfirmed },
    ];
  }
</script>

<section>
  <h1 class="comic-title">{t.adminTitle}</h1>
  <p class="muted note intro">{t.adminIntro}</p>

  {#if token === null}
    <p class="notice surface">{t.adminSignedOut}</p>
  {:else if view.kind === 'loading'}
    <p class="notice muted" aria-live="polite">{t.loading}</p>
  {:else if view.kind === 'denied'}
    <p class="notice surface">{t.adminDenied}</p>
  {:else if view.kind === 'error'}
    <div class="notice surface" role="alert">
      <p>{view.message}</p>
      <button class="btn" type="button" onclick={() => (reloads += 1)}>{t.retry}</button>
    </div>
  {:else}
    {@const overview = view.overview}
    <div class="toolbar">
      <p class="muted note">{t.adminAsOf(moment.format(new Date(overview.generatedAt)))}</p>
      <button class="btn btn--quiet" type="button" onclick={() => (reloads += 1)}>{t.adminRefresh}</button>
    </div>

    <h2>{t.adminFiguresTitle}</h2>
    <ul class="tiles">
      {#each figures(overview) as tile (tile.label)}
        <li class="tile surface">
          <span class="tile-label">{tile.label}</span>
          <span class="tile-value">{number.format(tile.value)}</span>
        </li>
      {/each}
    </ul>

    <h2>{t.adminListTitle}</h2>
    <div class="table-wrap surface">
      <table>
        <thead>
          <tr>
            <th scope="col">{t.adminColHandle}</th>
            <th scope="col">{t.adminColCreated}</th>
            <th scope="col">{t.adminColLastSeen}</th>
            <th scope="col" class="num">{t.adminColDevices}</th>
          </tr>
        </thead>
        <tbody>
          {#each overview.accounts as account (account.handle)}
            <tr class:faint={account.probe}>
              <th scope="row">
                <span class="handle">{account.handle}</span>
                {#if !account.verified}<span class="badge">{t.adminUnconfirmedBadge}</span>{/if}
                {#if account.probe}<span class="badge">{t.adminProbeBadge}</span>{/if}
              </th>
              <td>{day.format(new Date(account.createdAt))}</td>
              <td>
                {#if account.lastSeen === null}
                  <span class="muted">{t.adminNoDevice}</span>
                {:else}
                  {moment.format(new Date(account.lastSeen))}
                {/if}
              </td>
              <td class="num">{number.format(account.devices)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    {#if overview.accounts.some((a) => a.probe)}
      <p class="muted note">{t.adminProbeNote}</p>
    {/if}
  {/if}
</section>

<style>
  h1 {
    font-size: var(--text-2xl);
    margin: var(--space-2) 0 var(--space-3);
  }

  h2 {
    font-size: var(--text-lg);
    font-weight: var(--weight-bold);
    margin: var(--space-5) 0 var(--space-2);
  }

  .note {
    font-size: var(--text-sm);
    margin: 0;
  }

  .intro {
    max-width: var(--prose-max);
  }

  .notice {
    margin: var(--space-4) 0;
    display: grid;
    gap: var(--space-3);
    justify-items: start;
  }

  .toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
    margin-top: var(--space-4);
  }

  .tiles {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(9rem, 1fr));
    gap: var(--space-2);
  }

  .tile {
    display: grid;
    gap: var(--space-1);
    align-content: space-between;
    padding: var(--space-3);
  }

  .tile-label {
    font-size: var(--text-sm);
    color: var(--text-muted);
    line-height: var(--leading-snug);
  }

  .tile-value {
    font-size: var(--text-2xl);
    font-weight: var(--weight-semibold);
    font-variant-numeric: tabular-nums;
    line-height: var(--leading-tight);
  }

  /* The list scrolls sideways inside its own box on a narrow screen rather
     than widening the page. */
  .table-wrap {
    overflow-x: auto;
    padding: 0;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--text-sm);
  }

  th,
  td {
    text-align: start;
    padding: var(--space-2) var(--space-3);
    border-bottom: 1px solid var(--hairline);
    white-space: nowrap;
  }

  thead th {
    color: var(--text-muted);
    font-weight: var(--weight-semibold);
  }

  tbody th {
    font-weight: var(--weight-normal);
  }

  tbody tr:last-child > * {
    border-bottom: 0;
  }

  .handle {
    font-weight: var(--weight-semibold);
  }

  .num {
    text-align: end;
    font-variant-numeric: tabular-nums;
  }

  .faint {
    color: var(--text-muted);
  }

  .badge {
    display: inline-block;
    margin-inline-start: var(--space-2);
    padding: 0 var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-pill);
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
</style>
