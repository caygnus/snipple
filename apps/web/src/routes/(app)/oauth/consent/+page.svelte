<script lang="ts">
  import ConsentPage from "#modules/oauth/consent-page.svelte";

  let { data } = $props();
</script>

<ConsentPage rt={data.rt} />
