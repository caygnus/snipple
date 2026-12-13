const date = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" });

export const formatDate = (iso: string): string => date.format(new Date(iso));
