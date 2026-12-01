import { ApiError, api, postJson } from "./client";

// Mirrors backend/internal/auth. The session itself is an HttpOnly cookie: JavaScript never sees
// the token, it only learns *who* is signed in via /api/auth/me.

export type User = { id: number; email: string; created_at: string };
type UserResponse = { user: User };

/** The signed-in user, or null when signed out (401 is an expected answer, not an error). */
/** The signed-in user, or null. The API answers 200 {"user": null} when signed out. */
export async function getMe(): Promise<User | null> {
  try {
    return (await api<{ user: User | null }>("/auth/me")).user;
  } catch (err) {
    // An older API answered 401 for "signed out" (until the backend deploy catches up).
    if (err instanceof ApiError && err.status === 401) return null;
    throw err;
  }
}

export const login = async (email: string, password: string) =>
  (await postJson<UserResponse>("/auth/login", { email, password })).user;

export const register = async (email: string, password: string) =>
  (await postJson<UserResponse>("/auth/register", { email, password })).user;

export const logout = () => postJson<unknown>("/auth/logout");
