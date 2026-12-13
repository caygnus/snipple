<script lang="ts">
  import SignInPage from "#modules/auth/sign-in-page.svelte";

  let { data } = $props();
</script>

<SignInPage rt={data.rt} />
