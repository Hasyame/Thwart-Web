<script lang="ts">
  import type { Strings } from '../lib/i18n';
  import { TOP_BAR, visible, type ActiveTarget, type NavTarget } from '../lib/nav';
  import Logo from './Logo.svelte';

  interface Props {
    t: Strings;
    onHome: () => void;
    onNavigate: (name: NavTarget) => void;
    hrefFor: (name: NavTarget) => string;
    active: ActiveTarget;
    onSettings: () => void;
    onAccount: () => void;
    /** The handle when somebody is signed in, so the button can show who. */
    accountHandle: string | null;
    /** Destinations this build has nothing to show for. */
    hidden?: ReadonlySet<NavTarget>;
  }

  const {
    t,
    onHome,
    onNavigate,
    hrefFor,
    active,
    onSettings,
    onAccount,
    accountHandle,
    hidden = new Set<NavTarget>(),
  }: Props =
    $props();

  function go(event: MouseEvent, name: NavTarget): void {
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
      return;
    }
    event.preventDefault();
    onNavigate(name);
  }

</script>

<!-- Android's current bars use warm surfaces; red remains an action accent. -->
<header>
  <div class="page bar">
    <button class="brand" onclick={onHome} type="button">
      <Logo size={28} withBackground />
      <span class="wordmark">{t.appName}</span>
    </button>

    <nav aria-label={t.appName}>
      {#each visible(TOP_BAR, hidden) as destination (destination.id)}
        <a
          href={hrefFor(destination.id)}
          class:home={destination.id === 'home'}
          class:current={active === destination.id ||
            (destination.id === 'search' && active === 'card') ||
            (destination.id === 'decks' && active === 'deck')}
          aria-current={active === destination.id ? 'page' : undefined}
          onclick={(event) => go(event, destination.id)}
        >
          {destination.label(t)}
        </a>
      {/each}
    </nav>

    <span class="spacer"></span>

    <!--
      The account, on every screen.

      Not in the overflow sheet with the settings: an account is the thing this
      app is about to be built around, and something reached by opening a menu
      and reading past four destinations is something most people never find.
      It shows who is signed in rather than only that somebody is, because
      "which account is this browser on" is the question it gets asked.
    -->
    <button
      class="account"
      class:on={accountHandle !== null}
      type="button"
      onclick={onAccount}
      aria-label={accountHandle === null ? t.accountSignIn : t.accountTitle}
    >
      {#if accountHandle === null}
        <!-- A word, not a glyph. A ring in the corner of a bar names nothing,
             and this is the control the app is about to be built around. -->
        <span class="label">{t.navSignIn}</span>
      {:else}
        <span class="initial" aria-hidden="true">{accountHandle.slice(0, 1).toUpperCase()}</span>
      {/if}
    </button>

    <button class="settings" type="button" onclick={onSettings} aria-label={t.settingsTitle}>
      <span aria-hidden="true">⚙</span>
    </button>
  </div>
</header>

<style>
  header {
    --text: var(--heading-ink);
    --text-muted: var(--heading-ink);
    --accent: var(--heading-ink);
    --accent-ink: var(--heading-fill);
    --accent-soft: var(--heading-hover);
    --surface-2: var(--heading-hover);
    --border: var(--heading-ink);
    position: sticky;
    top: 0;
    z-index: 20;
    background: var(--heading-fill);
    color: var(--heading-ink);
    border-bottom: var(--panel-width) solid var(--hairline);
    /* The status bar sits over this on an installed iOS app, which declares
       `black-translucent` precisely so the bar can extend under it. */
    padding-top: env(safe-area-inset-top);
  }

  .bar {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 56px;
    padding-bottom: 0;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--tap-min);
    padding-inline: var(--space-1);
    margin-inline-start: calc(var(--space-1) * -1);
    background: none;
    border: 0;
    border-radius: var(--radius-sm);
    color: inherit;
    cursor: pointer;
  }

  .wordmark {
    font-size: var(--text-lg);
    font-weight: var(--weight-bold);
    letter-spacing: var(--tracking-tight);
  }

  /*
   * Nothing between the brand and the settings on a phone.
   *
   * The bar carried the page name for a while, which put it on screen twice:
   * every page already opens with its own heading, and that one is allowed to
   * wrap where a bar is not.
   */
  nav {
    display: none;
  }

  .spacer {
    flex: 1;
  }

  .settings {
    display: grid;
    place-items: center;
    min-width: var(--tap-min);
    min-height: var(--tap-min);
    border: 0;
    border-radius: var(--radius-pill);
    background: none;
    color: var(--text-muted);
    font-size: var(--text-lg);
    cursor: pointer;
  }

  .settings:hover {
    background: var(--surface-2);
    color: var(--text);
  }

  .account {
    display: grid;
    place-items: center;
    min-width: var(--tap-min);
    min-height: var(--tap-min);
    border: 0;
    border-radius: var(--radius-pill);
    background: none;
    color: var(--text-muted);
    font-size: var(--text-lg);
    cursor: pointer;
  }

  /* Outlined, so the word reads as something to press rather than as a caption
     sitting next to the brand. */
  .account .label {
    padding: var(--space-1) var(--space-3);
    border: 1px solid var(--border);
    border-radius: var(--radius-pill);
    color: var(--text);
    font-size: var(--text-sm);
    font-weight: var(--weight-semibold);
    white-space: nowrap;
  }

  .account:hover .label {
    border-color: var(--accent);
    color: var(--accent);
  }

  .account:hover {
    background: var(--surface-2);
    color: var(--text);
  }

  /* Signed in, and said with a filled mark rather than only a colour: this is
     the one control whose two states have to be told apart at a glance. */
  .account.on .initial {
    display: grid;
    place-items: center;
    width: 2rem;
    height: 2rem;
    border-radius: var(--radius-pill);
    background: var(--accent);
    color: var(--accent-ink);
    font-size: var(--text-sm);
    font-weight: var(--weight-bold);
  }

  /*
   * Wide enough for the destinations to sit on the bar itself, which is where
   * a pointer expects them. Below this the tab bar has them.
   *
   * Measured, never guessed, and on the worst case: French, signed out (the
   * sign-in button is wider than the initial), and somebody who owns a Versus
   * box, which makes thirteen labels. Versus is hidden for everybody else, so
   * the default profile shows twelve and proves nothing.
   *
   * At the body size those thirteen need a 1635px window, and the page is
   * never wider than 92rem (1472px): they wrapped to two rows on every screen
   * there is. At --text-sm with --space-2 of padding they need 1387px, plus a
   * scrollbar. So all thirteen from 90rem, and from 85rem to 90rem all but
   * Home, which the brand beside them already is.
   *
   * Adding a destination or lengthening a label means measuring again.
   *
   * Kept in step with BottomNav and the body padding in app.css. The 56rem in
   * the two dialogs is a different question — sheet or centred dialog — and is
   * deliberately left where it is.
   */
  @media (min-width: 85rem) {
    .spacer {
      display: none;
    }

    nav {
      display: flex;
      flex: 1;
      flex-wrap: wrap;
      gap: 2px;
      justify-content: flex-end;
      min-width: 0;
    }

    nav a {
      display: flex;
      align-items: center;
      min-height: var(--tap-min);
      padding-inline: var(--space-2);
      border-radius: var(--radius-pill);
      color: var(--text-muted);
      font-size: var(--text-sm);
      text-decoration: none;
      font-weight: var(--weight-medium);
      white-space: nowrap;
    }

    nav a:hover {
      background: var(--surface-2);
      color: var(--text);
    }

    nav a.current {
      background: var(--accent-soft);
      color: var(--accent);
      font-weight: var(--weight-semibold);
    }
  }

  @media (min-width: 85rem) and (max-width: 89.99rem) {
    nav a.home {
      display: none;
    }
  }
</style>
