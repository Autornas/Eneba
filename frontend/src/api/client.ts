import { wakeTracker } from "./wake";

// Thin fetch wrapper. All requests go to the same origin under /api
// (Vite proxy in dev, Vercel rewrite in prod), so cookies are first-party and no CORS is needed.

export class ApiError extends Error {
  readonly status: number;
  readonly body: unknown;

  constructor(status: number, message: string, body: unknown) {
    super(message);
    this.status = status;
    this.body = body;
  }
}

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  // Report to the "Waking up the server…" tracker (api/wake.ts): slow requests and transient
  // failures show the notice; any success hides it. Retries are decided elsewhere (resilience.ts).
  const id = wakeTracker.begin();
  let res: Response;
  try {
    res = await fetch(`/api${path}`, {
      credentials: "same-origin",
      ...init,
      headers: { Accept: "application/json", ...init?.headers },
    });
  } catch (err) {
    // An abort (newer search, page left) says nothing about the server.
    wakeTracker.end(id, err instanceof DOMException && err.name === "AbortError" ? "other" : "transient");
    throw err;
  }
  wakeTracker.end(id, res.status === 502 || res.status === 503 || res.status === 504 ? "transient" : "ok");

  const isJson = res.headers.get("content-type")?.includes("application/json");
  const body: unknown = isJson ? await res.json() : await res.text();

  if (!res.ok) {
    const message =
      typeof body === "object" && body !== null && "error" in body
        ? String((body as { error: unknown }).error)
        : `HTTP ${res.status}`;
    throw new ApiError(res.status, message, body);
  }
  return body as T;
}

/**
 * POST with a JSON body. The API only accepts state-changing requests as application/json
 * (its CSRF guard answers 415 otherwise), so every mutation goes through here.
 */
export function postJson<T>(path: string, data: unknown = {}, headers?: Record<string, string>): Promise<T> {
  return api<T>(path, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...headers },
    body: JSON.stringify(data),
  });
}
