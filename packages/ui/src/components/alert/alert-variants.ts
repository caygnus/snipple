import { cva } from "class-variance-authority";

export const alertVariants = cva("rounded-lg border p-3 text-sm", {
  variants: {
    tone: {
      info: "border-line bg-surface-raised text-text-primary",
      success: "border-line bg-highlight-bg text-highlight-text",
      error: "border-danger bg-surface-raised text-danger",
    },
  },
});
