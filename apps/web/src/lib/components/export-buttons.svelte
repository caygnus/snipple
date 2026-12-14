<script lang="ts">
  import { createMutation } from "@tanstack/svelte-query";
  import { Alert, Button } from "@snipple/ui";
  import { tap } from "#lib/analytics.ts";
  import { errorMessage } from "#lib/api-error.ts";
  import { downloadExport, type ExportFormat } from "#lib/export.ts";
  import type { Runtime } from "#lib/runtime.ts";

  let { rt }: { rt: Runtime } = $props();

  const download = createMutation(() => ({
    mutationFn: (format: ExportFormat) => {
      tap("export_download");
      return downloadExport(rt, format);
    },
  }));
  const busy = (format: ExportFormat) =>
    download.isPending && download.variables === format;
</script>

<div class="flex flex-col gap-3">
  <div class="flex flex-wrap gap-3">
    <Button variant="outline" busy={busy("json")} disabled={download.isPending} onclick={() => download.mutate("json")}>
      Download JSON
    </Button>
    <Button variant="outline" busy={busy("csv")} disabled={download.isPending} onclick={() => download.mutate("csv")}>
      Download CSV
    </Button>
  </div>
  {#if download.error}<Alert tone="error">{errorMessage(download.error)}</Alert>{/if}
</div>
