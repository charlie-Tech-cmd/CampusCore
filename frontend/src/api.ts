const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? "").replace(/\/+$/, "");

export class ApiError extends Error {
  readonly status: number;

  constructor(
    message: string,
    status: number,
  ) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

export interface ApiPage<T> {
  items: T[];
  limit: number;
  offset: number;
  hasMore: boolean;
}

function getErrorMessage(payload: unknown, fallback: string): string {
  if (typeof payload === "string" && payload.trim()) {
    return payload;
  }
  if (payload && typeof payload === "object") {
    const body = payload as Record<string, unknown>;
    if (typeof body.error === "string" && body.error.trim()) {
      return body.error;
    }
    if (typeof body.message === "string" && body.message.trim()) {
      return body.message;
    }
  }
  return fallback;
}

async function requestPayload(
  path: string,
  options: RequestInit = {},
): Promise<{ payload: unknown; response: Response }> {
  const headers = new Headers(options.headers);
  if (options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    credentials: "include",
    headers,
  });
  const text = await response.text();
  let payload: unknown;

  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = text;
    }
  }

  if (!response.ok) {
    throw new ApiError(
      getErrorMessage(payload, `Request failed (${response.status})`),
      response.status,
    );
  }

  return { payload, response };
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const { payload } = await requestPayload(path, options);
  return payload as T;
}

export async function apiRequestPage<T>(
  path: string,
  options: RequestInit = {},
): Promise<ApiPage<T>> {
  const { payload, response } = await requestPayload(path, options);
  const limit = Number(response.headers.get("X-Page-Limit"));
  const offset = Number(response.headers.get("X-Page-Offset"));
  const hasMoreHeader = response.headers.get("X-Page-Has-More");
  if (
    !Array.isArray(payload)
    || !Number.isInteger(limit)
    || !Number.isInteger(offset)
    || (hasMoreHeader !== "true" && hasMoreHeader !== "false")
  ) {
    throw new ApiError("The server returned invalid pagination metadata", response.status);
  }
  return {
    items: payload as T[],
    limit,
    offset,
    hasMore: hasMoreHeader === "true",
  };
}
