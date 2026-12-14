<script lang="ts">
  import { Alert, Button, Card } from "@snipple/ui";
  import { send, type SignInReply } from "../lib/messages";

  let { onSignedIn, onServer }: { onSignedIn: () => void; onServer: () => void } =
    $props();

  let busy = $state(false);
  let failed = $state(false);

  const signIn = async () => {
    busy = true;
    failed = false;
    try {
      const r = await send<SignInReply>({ type: "sign-in-google" });
      if (r.ok) onSignedIn();
      else failed = r.code === "failed";
    } catch {
      failed = true;
    } finally {
      busy = false;
    }
  };
</script>

<Card class="flex flex-col gap-3">
  <p class="text-heading">Save to Snipple</p>
  {#if failed}
    <Alert tone="error">Couldn't sign in with Google. Try again.</Alert>
  {/if}
  <Button {busy} onclick={signIn}>Continue with Google</Button>
  <button
    type="button"
    class="self-center rounded text-caption text-text-secondary underline focus-visible:outline-2 focus-visible:outline-focus-ring"
    onclick={onServer}
  >
    Use a self-hosted server
  </button>
</Card>
