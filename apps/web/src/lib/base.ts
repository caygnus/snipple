// The same value as SvelteKit's paths.base (vite.config.ts); SvelteKit 3 no longer exports `base`.
export const base: string = import.meta.env.PUBLIC_BASE_PATH ?? "";
