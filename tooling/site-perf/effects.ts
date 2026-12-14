import type { Profile } from "./lib.ts";

export type Theme = "light" | "dark";
export type Mode = "default" | "reduced" | "off";
export type ViewportName = Profile["name"];

export interface Step {
  do: "hover" | "click" | "press";
  selector: string;
  key?: string;
}
export type Waypoint =
  | { x: number; y: number; press?: boolean }
  | { leave: true };

interface Shared {
  id: string;
  url?: string;
  viewports?: ViewportName[];
  themes?: Theme[];
  modes?: Mode[];
  fresh?: boolean;
  tolerancePx?: number;
}
export interface TimeEffect extends Shared {
  kind: "time";
  target: string;
  times: number[];
}
export interface ScrollEffect extends Shared {
  kind: "scroll";
  anchor: string;
  offsets: number[];
  capture?: string;
}
export interface PointerEffect extends Shared {
  kind: "pointer";
  target: string;
  moves: Waypoint[];
  watch: string[];
  capture?: string;
}
export interface StateEffect extends Shared {
  kind: "state";
  steps: Step[];
  capture?: string;
  wait?: number;
}
export type Effect = TimeEffect | ScrollEffect | PointerEffect | StateEffect;

const range = (from: number, to: number, step: number) =>
  Array.from(
    { length: Math.floor((to - from) / step) + 1 },
    (_, i) => from + i * step,
  );

const REVEAL = [-800, -650, -500, -350, -200, -50];
const ALL_MODES: Mode[] = ["default", "reduced", "off"];
const FINE: ViewportName[] = ["desktop"];

export const effects: Effect[] = [
  {
    id: "hero-entrance",
    kind: "time",
    target: ".hero",
    times: [0, 150, 300, 500, 800, 1200, 1800, 2600, 3500],
    modes: ALL_MODES,
  },
  {
    id: "hero-loop",
    kind: "time",
    target: ".hero-demo .phone",
    times: range(0, 15000, 1000),
  },
  {
    id: "hero-cards-bob",
    kind: "time",
    target: ".hero-demo",
    times: [2000, 3500, 5000, 6500, 8000],
  },
  {
    id: "btn-sheen",
    kind: "time",
    target: ".btn.play",
    times: [0, 2000, 2500, 3000, 3500, 4000, 5000, 7000],
  },
  {
    id: "hero-tilt",
    kind: "pointer",
    target: ".hero",
    capture: ".hero-demo",
    viewports: FINE,
    moves: [
      { x: 0.5, y: 0.5 },
      { x: 0.95, y: 0.15 },
      { x: 0.05, y: 0.9 },
      { x: 0.5, y: 0.5 },
      { leave: true },
    ],
    watch: [".hero-demo .phone", ".save-card"],
  },
  {
    id: "hero-magnet",
    kind: "pointer",
    target: ".hero-ctas .btn.play",
    capture: ".hero-ctas",
    viewports: FINE,
    moves: [
      { x: 0.5, y: 0.5 },
      { x: 0.9, y: 0.2 },
      { x: 0.1, y: 0.9 },
      { leave: true },
    ],
    watch: [".hero-ctas .btn"],
  },
  {
    id: "cursor",
    kind: "pointer",
    target: ".hero-ctas .btn.play",
    viewports: FINE,
    modes: ALL_MODES,
    moves: [
      { x: -2, y: -3 },
      { x: 0.5, y: 0.5 },
      { x: 0.5, y: 0.5, press: true },
      { x: 3, y: 4 },
      { leave: true },
    ],
    watch: [".cur-dot", ".cur-ring"],
  },
  {
    id: "cursor-text",
    kind: "pointer",
    target: "#wl-email",
    viewports: FINE,
    moves: [
      { x: 0.5, y: 0.5 },
      { x: 0.5, y: 3 },
    ],
    watch: [".cur-dot", ".cur-ring"],
  },
  {
    id: "strip-drift",
    kind: "time",
    target: ".strip",
    times: [0, 5000, 11000, 22000, 33000, 44000],
    modes: ALL_MODES,
  },
  {
    id: "strip-hover",
    kind: "state",
    steps: [{ do: "hover", selector: ".strip" }],
    capture: ".strip",
    viewports: FINE,
  },
  {
    id: "rise-problem",
    kind: "scroll",
    anchor: ".problem",
    offsets: REVEAL,
    modes: ALL_MODES,
  },
  { id: "rise-vs-table", kind: "scroll", anchor: ".vs", offsets: REVEAL },
  {
    id: "rise-features",
    kind: "scroll",
    anchor: ".feat-grid",
    offsets: [-800, -600, -400, -200, 0, 200],
  },
  {
    id: "rise-proof-trust",
    kind: "scroll",
    anchor: ".proof",
    offsets: [...REVEAL, 300, 600, 900],
  },
  { id: "rise-faq", kind: "scroll", anchor: ".acc", offsets: REVEAL },
  { id: "rise-signoff", kind: "scroll", anchor: ".ink", offsets: REVEAL },
  {
    id: "how-pinned",
    kind: "scroll",
    anchor: "#how",
    offsets: range(-300, 1500, 150),
    viewports: FINE,
    modes: ALL_MODES,
  },
  {
    id: "how-loop",
    kind: "time",
    target: "#how .steps",
    times: range(0, 12000, 1000),
    viewports: ["mobile"],
  },
  {
    id: "feature-lead",
    kind: "time",
    target: ".fc-lead",
    times: [0, 1500, 3000, 6000],
  },
  {
    id: "feature-visuals",
    kind: "time",
    target: ".feat-grid",
    times: [0, 1000, 2500, 5000],
  },
  {
    id: "feature-card-hover",
    kind: "state",
    steps: [{ do: "hover", selector: ".fc:nth-child(1)" }],
    capture: ".feat-grid",
    viewports: FINE,
  },
  {
    id: "assistants-loop",
    kind: "time",
    target: ".ai-stage",
    times: [0, 1000, 2000, 3000, 4500],
    fresh: true,
  },
  {
    id: "assistants-tabs",
    kind: "state",
    steps: [
      { do: "click", selector: ".ai-tab:nth-of-type(2)" },
      { do: "click", selector: ".ai-tab:nth-of-type(3)" },
      { do: "press", selector: ".ai-tab:nth-of-type(3)", key: "ArrowLeft" },
    ],
    capture: ".ai-stage",
  },
  {
    id: "faq-accordion",
    kind: "state",
    steps: [
      { do: "click", selector: ".acc-i:nth-child(2) summary" },
      { do: "click", selector: ".acc-i:nth-child(2) summary" },
    ],
    capture: ".acc",
  },
  {
    id: "waitlist-states",
    kind: "state",
    steps: [
      { do: "click", selector: "#wl-email" },
      { do: "click", selector: ".wl-form button" },
    ],
    capture: ".wl",
  },
  {
    id: "footer-scroll",
    kind: "scroll",
    anchor: ".foot",
    offsets: [-700, -500, -300, -100, 100],
  },
  {
    id: "nav-blur",
    kind: "scroll",
    anchor: ".hero",
    offsets: [0, 200, 600, 1400, 2400],
    capture: ".nav",
  },
  {
    id: "theme-toggle-desktop",
    kind: "state",
    steps: [{ do: "click", selector: ".theme-toggle" }],
    viewports: FINE,
    wait: 1200,
  },
  {
    id: "theme-toggle-phone",
    kind: "state",
    steps: [
      { do: "click", selector: ".menu summary" },
      { do: "click", selector: ".menu-panel .theme-toggle" },
    ],
    viewports: ["mobile"],
    wait: 1200,
  },
  {
    id: "motion-toggle",
    kind: "state",
    steps: [{ do: "click", selector: ".motion-toggle" }],
    wait: 1200,
  },
  {
    id: "cta-bar",
    kind: "scroll",
    anchor: ".hero",
    offsets: [0, 450, 520, 580, 640, 760],
    viewports: ["mobile"],
  },
  {
    id: "anchor-scroll",
    kind: "state",
    steps: [{ do: "click", selector: ".hero-note a" }],
    wait: 2000,
  },
  {
    id: "blog-read-bar",
    kind: "scroll",
    url: "/blog/welcome",
    anchor: "html",
    offsets: [0, 150, 300, 450, 600, 900],
  },
  {
    id: "blog-card-hover",
    kind: "state",
    url: "/blog",
    steps: [{ do: "hover", selector: ".post-card" }],
    capture: ".post-card",
    viewports: FINE,
  },
  {
    id: "page-hero-entrance",
    kind: "time",
    url: "/pricing",
    target: ".page-hero",
    times: [0, 200, 500, 900, 1500],
  },
];
