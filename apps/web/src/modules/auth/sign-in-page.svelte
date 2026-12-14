<script lang="ts">
  import { page } from "$app/state";
  import { Alert, Button, Input } from "@snipple/ui";
  import type { Runtime } from "#lib/runtime.ts";
  import GoogleIcon from "./components/google-icon.svelte";
  import { sendMagicLink, signInWithGoogle } from "./lib/auth.ts";

  let { rt }: { rt: Runtime } = $props();

  const next = $derived(page.url.searchParams.get("next") ?? "/");

  let email = $state("");
  let sent = $state(false);
  let busy = $state<"google" | "email" | null>(null);
  let failure = $state<string | null>(null);

  const run = async (kind: "google" | "email", task: () => Promise<void>) => {
    busy = kind;
    failure = null;
    try {
      await task();
    } catch {
      failure =
        kind === "google"
          ? "Couldn't start sign-in with Google. Try again."
          : "Couldn't send the link. Check the address and try again.";
      busy = null;
    }
  };

  const google = () => run("google", () => signInWithGoogle(rt, next));

  const emailMe = (event: SubmitEvent) => {
    event.preventDefault();
    return run("email", async () => {
      await sendMagicLink(rt, email.trim(), next);
      sent = true;
      busy = null;
    });
  };
</script>

<svelte:head>
  <title>Sign in · Snipple</title>
</svelte:head>

<main class="grid min-h-dvh lg:grid-cols-2">
  <section class="flex flex-col px-6 py-8 sm:px-10">
    <a class="inline-flex items-center gap-2 self-start text-heading" href="/" aria-label="Snipple home">
      <svg aria-hidden="true" width="28" height="28" viewBox="0 0 100 100">
        <rect class="mark-bg" width="100" height="100" rx="22" />
        <g transform="rotate(8 50 50)">
          <path d="M34 16H66A6 6 0 0 1 72 22V51.68L28 54.32V22A6 6 0 0 1 34 16Z" fill="#FFFFFF" />
          <path d="M28 57.82L72 55.18V85L50 73L28 85Z" fill="#FFE14D" />
        </g>
      </svg>
      snipple
    </a>

    <div class="mx-auto flex w-full max-w-sm flex-1 flex-col justify-center gap-8 py-12">
      <header class="enter flex flex-col gap-2">
        <h1 class="text-display">Sign in</h1>
        <p class="text-text-secondary">
          Remember what they said? That's enough to find it.
        </p>
      </header>

      <div class="enter flex flex-col gap-3" style="animation-delay: 80ms">
        <Button busy={busy === "google"} disabled={busy !== null} onclick={google}>
          <GoogleIcon />
          Continue with Google
        </Button>

        <div class="flex items-center gap-3 text-caption text-text-secondary" role="separator">
          <span class="h-px flex-1 bg-line"></span>
          or use your email
          <span class="h-px flex-1 bg-line"></span>
        </div>

        {#if sent}
          <Alert tone="info">
            Check your email for a sign-in link. Open it in this browser.
          </Alert>
        {:else}
          <form class="flex flex-col gap-3" onsubmit={emailMe}>
            <label class="flex flex-col gap-1 text-label" for="email">
              Email
              <Input
                id="email"
                type="email"
                name="email"
                autocomplete="email"
                placeholder="you@example.com"
                required
                bind:value={email}
              />
            </label>
            <Button
              type="submit"
              variant="outline"
              busy={busy === "email"}
              disabled={busy !== null}
            >
              Email me a sign-in link
            </Button>
          </form>
        {/if}

        {#if failure}
          <Alert tone="error">{failure}</Alert>
        {/if}
      </div>

      <ul class="enter flex flex-col gap-2 border-t border-line pt-6 text-caption text-text-secondary" style="animation-delay: 160ms">
        <li class="flex gap-2"><span aria-hidden="true">✓</span>We never ask for your password.</li>
        <li class="flex gap-2"><span aria-hidden="true">✓</span>Export everything and leave whenever you like.</li>
      </ul>
    </div>
  </section>

  <aside class="panel relative hidden overflow-hidden lg:flex" aria-hidden="true">
    <div class="dots"></div>
    <div class="relative m-auto flex w-full max-w-md flex-col gap-5 px-10">
      <p class="text-caption opacity-70">You type what you remember</p>
      <div class="search">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="6.5" /><path d="M20 20l-4.2-4.2" /></svg>
        <span class="typed">the cook who burned the garlic</span>
      </div>
      <p class="text-caption opacity-70">Snipple finds the moment</p>
      <div class="result">
        <div class="thumb"></div>
        <div class="flex min-w-0 flex-col gap-1">
          <p class="text-label">Weeknight noodles in 15 minutes</p>
          <p class="quote">"…then you <mark>burn the garlic</mark>, on purpose, that's the flavour."</p>
          <p class="text-caption opacity-60">Saved in March · said at 2:14</p>
        </div>
      </div>
    </div>
  </aside>
</main>

<style>
  .enter {
    animation: enter 0.6s cubic-bezier(0.2, 0.7, 0.2, 1) both;
  }

  @keyframes enter {
    from {
      opacity: 0;
      translate: 0 12px;
    }
  }

  .mark-bg {
    fill: light-dark(#1c1b18, #3a3832);
  }

  .panel {
    background: light-dark(#1c1b18, #26241f);
    border-left: 1px solid var(--color-line);
    color: #faf9f6;
  }

  .dots {
    position: absolute;
    inset: 0;
    background: radial-gradient(circle at 1px 1px, rgb(255 255 255 / 0.1) 1px, transparent 0) 0 0 / 22px 22px;
    mask-image: radial-gradient(ellipse 70% 60% at 50% 50%, #000, transparent);
  }

  .search {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 52px;
    padding: 0 18px;
    border-radius: 999px;
    background: #faf9f6;
    color: #1c1b18;
    font-weight: 500;
    overflow: hidden;
    white-space: nowrap;
  }

  .typed {
    overflow: hidden;
    border-right: 2px solid currentColor;
    animation:
      type 2.4s steps(30, end) 0.4s both,
      caret 0.9s step-end infinite;
  }

  @keyframes type {
    from {
      max-width: 0;
    }
    to {
      max-width: 100%;
    }
  }

  @keyframes caret {
    50% {
      border-color: transparent;
    }
  }

  .result {
    display: flex;
    gap: 14px;
    padding: 14px;
    border-radius: 18px;
    background: rgb(255 255 255 / 0.06);
    border: 1px solid rgb(255 255 255 / 0.12);
    animation: enter 0.7s cubic-bezier(0.2, 0.7, 0.2, 1) 2.9s both;
  }

  .thumb {
    flex: none;
    width: 64px;
    height: 84px;
    border-radius: 10px;
    background: linear-gradient(160deg, #e9b872, #b5562d);
  }

  .quote {
    font-family: "Fraunces", Georgia, serif;
    font-style: italic;
    font-size: 1.0625rem;
    line-height: 1.5rem;
  }

  mark {
    background: #ffe14d;
    color: #1c1b18;
    padding: 0 3px;
    border-radius: 3px;
  }

  @media (prefers-reduced-motion: reduce) {
    .enter,
    .result,
    .typed {
      animation: none;
    }

    .typed {
      border-right: 0;
    }
  }
</style>
