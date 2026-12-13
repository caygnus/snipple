<script lang="ts">
  import { pieces } from "../lib/copy.ts";
  import { SAVED_POST_SCHEMA_URL } from "../lib/upload.ts";

  let { text }: { text: string } = $props();
</script>

{#each pieces(text) as p, i (i)}
  {#if p.kind === "bold"}
    <strong>{p.text}</strong>
  {:else if p.kind === "code"}
    <code>{p.text}</code>
  {:else if p.kind === "link"}
    <a
      href={SAVED_POST_SCHEMA_URL}
      target="_blank"
      rel="noopener noreferrer"
      class="underline"
    >
      <code>{p.text}</code>
    </a>
  {:else}
    {p.text}
  {/if}
{/each}
