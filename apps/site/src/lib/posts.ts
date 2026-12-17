import { getCollection, type CollectionEntry } from "astro:content";

export const getRelatedPosts = async (
  post: CollectionEntry<"blog">,
  count: number,
) => {
  const others = (await getPosts()).filter(({ id }) => id !== post.id);
  const sameCluster = others.filter(
    ({ data }) => data.cluster === post.data.cluster,
  );
  return [
    ...sameCluster,
    ...others.filter((p) => !sameCluster.includes(p)),
  ].slice(0, count);
};

export const getPosts = async () =>
  (await getCollection("blog")).sort(
    (a, b) => b.data.date.valueOf() - a.data.date.valueOf(),
  );
