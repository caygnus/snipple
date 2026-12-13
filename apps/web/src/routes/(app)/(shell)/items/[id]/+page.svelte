<script lang="ts">
  import { page } from "$app/state";
  import ItemPage from "#modules/item/item-page.svelte";

  let { data } = $props();
</script>

{#key page.params.id}
  <ItemPage rt={data.rt} id={page.params.id ?? ""} />
{/key}
