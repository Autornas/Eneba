// Client-side checks that mirror the server's rules, for instant inline errors.
// The server still validates everything; these only save a round trip.

export const MIN_PASSWORD = 8;
export const MAX_PASSWORD_BYTES = 72; // bcrypt ignores anything after 72 bytes

const byteLength = (s: string) => new TextEncoder().encode(s).length;

export function emailError(email: string): string | null {
  const e = email.trim();
  if (!e) return "Enter your email";
  if (e.length > 254 || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(e)) return "Enter a valid email address";
  return null;
}

export function passwordError(pw: string): string | null {
  if (pw.length < MIN_PASSWORD) return `Use at least ${MIN_PASSWORD} characters`;
  if (byteLength(pw) > MAX_PASSWORD_BYTES) return "Too long: max 72 bytes (letters like ą count as 2)";
  return null;
}
