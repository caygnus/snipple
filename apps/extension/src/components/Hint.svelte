<script lang="ts">
  import { Card } from "@snipple/ui";

  let { text }: { text: string } = $props();
</script>

<Card>
  <p class="text-body text-text-secondary">{text}</p>
</Card>
