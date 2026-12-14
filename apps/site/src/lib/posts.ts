interface Frontmatter {
  title: string;
  description: string;
  date: Date | string;
  updated?: Date | string;
}

const files = import.meta.glob<Frontmatter>("../content/blog/*.md", {
  eager: true,
  import: "frontmatter",
});
const id = (file: string) => file.slice(file.lastIndexOf("/") + 1, -3);

export const docIds = Object.keys(import.meta.glob("../content/docs/*.md")).map(
  id,
);

export const posts = Object.entries(files)
  .map(([file, { title, description, date, updated }]) => ({
    id: id(file),
    title,
    description,
    date: new Date(date),
    updated: updated ? new Date(updated) : undefined,
  }))
  .sort((a, b) => b.date.valueOf() - a.date.valueOf());
