export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

interface Result<T> {
  data?: T;
  error?: unknown;
  response: Response;
}

export const unwrap = async <T>(p: Promise<Result<T>>): Promise<T> => {
  let r: Result<T>;
  try {
    r = await p;
  } catch {
    throw new ApiError(0, "network", "Network request failed");
  }
  if (!r.response.ok) {
    const body: { code?: string; message?: string } = r.error ?? {};
    throw new ApiError(
      r.response.status,
      body.code ?? "unknown",
      body.message ?? r.response.statusText,
    );
  }
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- a 2xx has data unless the operation returns no body, where T is void
  return r.data as T;
};

export const errorMessage = (e: unknown): string => {
  if (!(e instanceof ApiError)) return "Something went wrong. Try again.";
  if (e.status === 0) return "Can't reach the server. Check your connection.";
  if (e.status === 429)
    return "Too many requests. Wait a minute and try again.";
  if (e.status === 501) return "This isn't ready on this server yet.";
  if (e.status >= 500) return "Something went wrong on the server. Try again.";
  return e.message;
};
