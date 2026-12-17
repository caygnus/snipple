export const formatDay = (date: Date) =>
  date.toLocaleDateString("en-GB", {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  });

export const readingMinutes = (body = "") =>
  Math.max(1, Math.round(body.split(/\s+/).length / 220));
