<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { Button } from "@snipple/ui";
  import { signOut } from "#lib/sign-out.ts";

  const links = [
    { href: "/", label: "Search" },
    { href: "/import", label: "Import" },
    { href: "/settings", label: "Settings" },
  ];

  let busy = $state(false);

  const leave = async () => {
    busy = true;
    try {
      await signOut();
      await goto("/sign-in");
    } finally {
      busy = false;
    }
  };
</script>

<header class="border-b border-line bg-surface-raised">
  <nav
    class="mx-auto flex max-w-3xl flex-wrap items-center gap-1 px-4 py-2"
    aria-label="Main"
  >
    <span class="mr-auto hidden text-heading sm:block">Snipple</span>
    {#each links as { href, label } (href)}
      <a
        {href}
        aria-current={page.url.pathname === href ? "page" : undefined}
        class="inline-flex h-11 items-center rounded-lg px-2 text-label sm:px-3 hover:bg-line aria-[current=page]:underline aria-[current=page]:underline-offset-8"
      >
        {label}
      </a>
    {/each}
    <Button variant="ghost" {busy} onclick={leave}>Sign out</Button>
  </nav>
</header>
