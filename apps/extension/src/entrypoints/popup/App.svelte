<script lang="ts">
  import { Button, Spinner } from "@snipple/ui";
  import type { Schemas } from "@snipple/api-client";
  import { onMount } from "svelte";

  import Hint from "../../components/Hint.svelte";
  import Preview from "../../components/Preview.svelte";
  import Result from "../../components/Result.svelte";
  import ServerForm from "../../components/ServerForm.svelte";
  import SignIn from "../../components/SignIn.svelte";
  import {
    send,
    type Capture,
    type ConnectReply,
    type SaveState,
  } from "../../lib/messages";
  import { loadPlatforms, type PlatformInfo } from "../../lib/platforms";
  import { popupApi } from "../../lib/popup-api";
  import { getServer, type ServerSettings } from "../../lib/server";

  type Screen =
    | { k: "loading" }
    | { k: "server"; code?: Extract<ConnectReply, { ok: false }>["code"] }
    | { k: "signin" }
    | { k: "hint"; text: string }
    | { k: "preview" }
    | { k: "result"; save: SaveState };

  const FRESH_MS = 10 * 60 * 1000;
  const HINT_PAGE = "This page can't be saved.";
  const HINT_FEED =
    "Open the post itself to save it, or right-click a post link and choose Save link to Snipple.";

  let screen = $state<Screen>({ k: "loading" });
  let signedIn = $state(false);
  let server = $state<ServerSettings | null>(null);
  let platforms = $state<PlatformInfo[] | null>(null);
  let collections = $state<Schemas["Collection"][] | null>(null);
  let capture = $state<Capture | null>(null);
  let tabId = $state<number | null>(null);
  let busy = $state(false);

  const show = (save: SaveState) => {
    if (save.phase === "error" && save.code === "signed_out") {
      signedIn = false;
      screen = { k: "signin" };
    } else {
      screen = { k: "result", save };
    }
  };

  const loadTab = async (s: ServerSettings) => {
    const [tab] = await browser.tabs.query({
      active: true,
      currentWindow: true,
    });
    if (tab?.id === undefined) {
      screen = { k: "hint", text: HINT_PAGE };
      return;
    }
    tabId = tab.id;
    const key = `session:save:${tab.id}` as const;
    storage.watch<SaveState | null>(key, (next) => {
      if (next && screen.k === "result") show(next);
    });
    const prev = await storage.getItem<SaveState>(key);
    if (prev && prev.url === tab.url && Date.now() - prev.at < FRESH_MS) {
      platforms = await loadPlatforms(s);
      show(prev);
      return;
    }
    const c = await send<Capture>({ type: "capture", tabId: tab.id });
    if (c.restricted && !/^https?:\/\//i.test(c.url)) {
      screen = { k: "hint", text: HINT_PAGE };
    } else if (c.isPost) {
      capture = c;
      const api = popupApi(s);
      const [list, folders] = await Promise.all([
        loadPlatforms(s),
        api
          .GET("/v1/collections")
          .then((r) => r.data ?? null)
          .catch(() => null),
      ]);
      platforms = list;
      collections = folders;
      screen = { k: "preview" };
    } else {
      screen = { k: "hint", text: HINT_FEED };
    }
  };

  const route = async () => {
    server = await getServer();
    if (!server) {
      screen = { k: "server" };
      return;
    }
    const token = await send<string | null>({ type: "get-token" });
    signedIn = token !== null;
    if (!signedIn) {
      screen = { k: "signin" };
      return;
    }
    await loadTab(server);
  };

  onMount(async () => {
    const r = await send<ConnectReply>({ type: "connect-server" });
    if (r.ok) await route();
    else screen = { k: "server", code: r.code };
  });

  const doSave = async (extra: { note?: string; collectionId?: string }) => {
    if (tabId === null || !capture) return;
    busy = true;
    try {
      show(await send<SaveState>({ type: "save", tabId, capture, ...extra }));
    } catch {
      show({
        phase: "error",
        url: capture.url,
        at: Date.now(),
        code: "server_error",
      });
    } finally {
      busy = false;
    }
  };

  const signOut = async () => {
    await send({ type: "sign-out" });
    signedIn = false;
    screen = { k: "signin" };
  };
</script>

<main class="flex w-[360px] flex-col gap-3 bg-surface-page p-4 text-text-primary">
  {#if screen.k === "loading"}
    <div class="flex justify-center p-6"><Spinner /></div>
  {:else if screen.k === "server"}
    <ServerForm
      code={screen.code}
      onConnected={route}
      onBack={signedIn || server ? () => void route() : undefined}
    />
  {:else if screen.k === "signin"}
    <SignIn
      onSignedIn={route}
      onServer={() => (screen = { k: "server" })}
    />
  {:else if screen.k === "hint"}
    <Hint text={screen.text} />
  {:else if screen.k === "preview" && capture && server}
    <Preview
      {capture}
      baseUrl={server.baseUrl}
      {platforms}
      {collections}
      {busy}
      onSave={doSave}
    />
  {:else if screen.k === "result" && server}
    <Result save={screen.save} {server} {platforms} />
  {/if}
  {#if signedIn && screen.k !== "loading"}
    <footer class="flex justify-end">
      <Button variant="ghost" size="sm" onclick={signOut}>Sign out</Button>
    </footer>
  {/if}
</main>
