import { defineCollection } from "astro/content/config";
import { glob } from "astro/loaders";
import { z } from "astro/zod";

export const clusters = ["export", "find", "privacy", "save-once"] as const;
export const intents = [
  "task",
  "learn",
  "compare",
  "proof",
  "opinion",
  "research",
] as const;

const docs = defineCollection({
  loader: glob({ pattern: "**/*.md", base: "./src/content/docs" }),
  schema: z.strictObject({
    title: z.string(),
    description: z.string(),
    order: z.number(),
  }),
});

const blog = defineCollection({
  loader: glob({ pattern: "**/*.md", base: "./src/content/blog" }),
  schema: z.strictObject({
    title: z.string(),
    description: z.string(),
    date: z.coerce.date(),
    cluster: z.enum(clusters),
    intent: z.enum(intents),
    infoGain: z.string().min(20),
    updated: z.coerce.date().optional(),
    faq: z
      .array(z.object({ question: z.string(), answer: z.string() }))
      .optional(),
  }),
});

export const collections = { docs, blog };
