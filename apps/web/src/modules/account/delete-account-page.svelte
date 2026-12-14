<script lang="ts">
  import { onMount } from "svelte";
  import LegalArticle from "#modules/legal/components/legal-article.svelte";
  import DeleteFlow from "./components/delete-flow.svelte";
  import { getRuntime, type Runtime } from "#lib/runtime.ts";

  let rt = $state<Runtime>();
  let failed = $state(false);

  onMount(() => {
    getRuntime().then((r) => (rt = r), () => (failed = true));
  });
</script>

<LegalArticle title="Delete your Snipple account">
  <ol class="flex list-decimal flex-col gap-1 pl-6">
    <li>Sign in.</li>
    <li>Download your data.</li>
    <li>Type DELETE.</li>
  </ol>
  <p>
    All your saves, notes, folders and imports, your Telegram link, apps you
    connected through MCP, and your sign-in. A paid subscription is cancelled.
    This can't be undone.
  </p>
  {#if rt}
    <DeleteFlow {rt} />
  {:else if failed}
    <p class="text-text-secondary">Can't reach the server. Reload to try again.</p>
  {/if}
</LegalArticle>
