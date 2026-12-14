<script lang="ts">
  import { onMount } from "svelte";
  import { Alert, Button, Card, Input } from "@snipple/ui";
  import { tap } from "#lib/analytics.ts";
  import { base } from "#lib/base.ts";
  import ExportButtons from "#lib/components/export-buttons.svelte";
  import type { Runtime } from "#lib/runtime.ts";
  import { signOut } from "#lib/sign-out.ts";
  import {
    canDelete,
    deleteErrorMessage,
    deleteMe,
    type DeleteStep,
  } from "../lib/delete.ts";

  let { rt }: { rt: Runtime } = $props();

  let email = $state<string>();
  let typed = $state("");
  let phase = $state<"idle" | "deleting" | "done" | "error">("idle");
  let failure = $state("");
  let ready = $state(false);

  const step = $derived<DeleteStep>(
    email === undefined
      ? "signed-out"
      : phase === "idle"
        ? canDelete(typed)
          ? "confirm"
          : "export"
        : phase,
  );

  onMount(async () => {
    const { data } = await rt.supabase.auth.getSession();
    email = data.session?.user.email;
    ready = true;
  });

  const remove = async () => {
    phase = "deleting";
    tap("delete_account");
    try {
      await deleteMe(rt);
      await signOut();
      email = undefined;
      phase = "done";
    } catch (error) {
      failure = deleteErrorMessage(error);
      phase = "error";
    }
  };
</script>

{#if phase === "done"}
  <Alert tone="success">Your account is deleted.</Alert>
{:else if ready && step === "signed-out"}
  <a
    href="{base}/sign-in?next={encodeURIComponent(`${base}/delete-account`)}"
    class="inline-flex min-h-12 items-center underline"
  >
    Sign in to continue
  </a>
{:else if ready}
  <Card class="flex flex-col gap-4">
    <p>Signed in as <strong>{email}</strong></p>
    <section class="flex flex-col gap-3">
      <h2 class="text-heading">Download your data first</h2>
      <ExportButtons {rt} />
    </section>
    <form
      class="flex flex-col gap-3"
      onsubmit={(event) => {
        event.preventDefault();
        if (canDelete(typed)) void remove();
      }}
    >
      <label class="flex flex-col gap-1">
        <span class="text-heading">Type DELETE to confirm</span>
        <Input bind:value={typed} autocomplete="off" autocapitalize="characters" />
      </label>
      {#if step === "error"}<Alert tone="error">{failure}</Alert>{/if}
      <div>
        <Button
          type="submit"
          variant="danger"
          busy={step === "deleting"}
          disabled={!canDelete(typed) || step === "deleting"}
        >
          Delete my account
        </Button>
      </div>
    </form>
  </Card>
{/if}
