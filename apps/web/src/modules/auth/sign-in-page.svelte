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

<main class="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-8 px-4">
  <header class="flex flex-col gap-2">
    <p class="text-heading">Snipple</p>
    <h1 class="text-display">Sign in</h1>
    <p class="text-text-secondary">
      Remember what they said? That's enough to find it.
    </p>
  </header>

  <div class="flex flex-col gap-3">
    <Button busy={busy === "google"} disabled={busy !== null} onclick={google}>
      <GoogleIcon />
      Continue with Google
    </Button>

    <p class="text-center text-caption text-text-secondary">or</p>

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

  <p class="text-caption text-text-secondary">
    We never ask for your password, and we can't lock you in.
  </p>
</main>
