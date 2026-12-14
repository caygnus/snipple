export interface Profile {
  name: "desktop" | "mobile";
  width: number;
  height: number;
  scale: number;
  touch: boolean;
}

export const desktop: Profile = {
  name: "desktop",
  width: 1440,
  height: 900,
  scale: 2,
  touch: false,
};

export const mobile: Profile = {
  name: "mobile",
  width: 390,
  height: 844,
  scale: 3,
  touch: true,
};
