<script lang="ts">
  import type { Snippet } from "svelte";
  import { alertVariants } from "./alert-variants";

  let {
    tone,
    children,
  }: { tone: "info" | "success" | "error"; children: Snippet } = $props();
</script>

<div
  class={alertVariants({ tone })}
  role={tone === "error" ? "alert" : "status"}
>
  {@render children()}
</div>
