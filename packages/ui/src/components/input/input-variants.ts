import { cva } from "class-variance-authority";

export const inputVariants = cva(
  "h-12 w-full rounded-lg border border-line bg-surface-raised px-3 text-text-primary placeholder:text-text-secondary focus-visible:outline-2 focus-visible:outline-focus-ring aria-[invalid=true]:border-danger",
);
