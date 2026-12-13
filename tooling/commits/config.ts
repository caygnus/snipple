import process from "node:process";

export const pullRequest = {
  body: process.env.PR_BODY ?? "",
  draft: process.env.PR_DRAFT === "true",
};
