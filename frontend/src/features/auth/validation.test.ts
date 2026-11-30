import { describe, expect, it } from "vitest";
import { emailError, passwordError } from "./validation";

describe("auth form validation (mirrors the server)", () => {
  it.each(["ann@example.com", "  ann@example.com  ", "a.b+c@sub.example.co.uk"])("accepts email %j", (e) => {
    expect(emailError(e)).toBeNull();
  });
  it.each(["", "   ", "ann", "ann@", "@example.com", "a@b", "a b@example.com"])("rejects email %j", (e) => {
    expect(emailError(e)).not.toBeNull();
  });

  it("enforces 8 characters to 72 bytes", () => {
    expect(passwordError("1234567")).not.toBeNull();
    expect(passwordError("12345678")).toBeNull();
    expect(passwordError("x".repeat(72))).toBeNull();
    expect(passwordError("x".repeat(73))).not.toBeNull();
    expect(passwordError("ą".repeat(36))).toBeNull(); // 72 bytes
    expect(passwordError("ą".repeat(37))).not.toBeNull(); // 37 characters but 74 bytes
  });
});
