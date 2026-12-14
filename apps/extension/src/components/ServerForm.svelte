<script lang="ts">
  import { Alert, Button, Card, Input } from "@snipple/ui";
  import { send, type ConnectReply } from "../lib/messages";

  type Code = Extract<ConnectReply, { ok: false }>["code"];

  let {
    code,
    onConnected,
    onBack,
  }: { code?: Code; onConnected: () => void; onBack?: () => void } = $props();

  const COPY: Record<Code, string> = {
    invalid: "Enter an https:// address",
    insecure: "Enter an https:// address",
    unreachable: "Couldn't reach that server",
    not_snipple: "That address isn't a Snipple server",
  };

  let url = $state("");
  let busy = $state(false);
  let failed = $state<Code | undefined>();
  const failure = $derived(failed ?? code);

  const connect = async (e: SubmitEvent) => {
    e.preventDefault();
    busy = true;
    try {
      const r = await send<ConnectReply>({ type: "connect-server", url });
      if (r.ok) onConnected();
      else failed = r.code;
    } catch {
      failed = "unreachable";
    } finally {
      busy = false;
    }
  };
</script>

<Card>
  <form class="flex flex-col gap-3" onsubmit={connect}>
    <label class="text-label" for="server-url">Server address</label>
    <Input
      id="server-url"
      type="url"
      placeholder="https://snipple.example.com"
      bind:value={url}
      invalid={failure !== undefined}
    />
    {#if failure}
      <Alert tone="error">{COPY[failure]}</Alert>
    {/if}
    <Button type="submit" {busy}>Connect</Button>
    {#if onBack}
      <Button type="button" variant="ghost" size="sm" onclick={onBack}>
        Back
      </Button>
    {/if}
  </form>
</Card>
