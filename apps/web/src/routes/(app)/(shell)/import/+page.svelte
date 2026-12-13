<script lang="ts">
  import ImportPage from "#modules/import/import-page.svelte";

  let { data } = $props();
</script>

<ImportPage rt={data.rt} />
