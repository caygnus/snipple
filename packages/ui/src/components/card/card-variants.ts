import { cva } from "class-variance-authority";

export const cardVariants = cva(
  "rounded-xl border border-line bg-surface-raised",
  {
    variants: {
      padding: {
        sm: "p-3",
        default: "p-5",
      },
    },
    defaultVariants: {
      padding: "default",
    },
  },
);
