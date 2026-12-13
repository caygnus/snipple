<script lang="ts">
  import SettingsPage from "#modules/settings/settings-page.svelte";

  let { data } = $props();
</script>

<SettingsPage rt={data.rt} />
