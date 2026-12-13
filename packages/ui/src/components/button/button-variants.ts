import { cva } from "class-variance-authority";

export const buttonVariants = cva(
  "inline-flex items-center justify-center gap-2 rounded-lg font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring disabled:pointer-events-none disabled:opacity-50",
  {
    variants: {
      variant: {
        primary:
          "bg-action-primary-bg text-action-primary-text hover:opacity-90",
        outline:
          "border border-line bg-surface-raised text-text-primary hover:bg-surface-page",
        ghost: "text-text-primary hover:bg-line",
        danger: "bg-danger text-surface-page hover:opacity-90",
      },
      size: {
        sm: "h-9 px-3 text-sm",
        default: "h-11 px-4",
        lg: "h-12 px-6",
      },
    },
    defaultVariants: {
      variant: "primary",
      size: "default",
    },
  },
);
