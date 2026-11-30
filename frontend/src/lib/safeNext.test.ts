import { describe, expect, it } from "vitest";
import { loginHref, safeNext } from "./safeNext";

describe("safeNext (open-redirect guard)", () => {
  it.each([
    ["/checkout", "/checkout"],
    ["/orders?page=2", "/orders?page=2"],
    ["/product/elden-ring-pc-steam-key-global#offers", "/product/elden-ring-pc-steam-key-global#offers"],
    ["/store?q=elden%20ring&platform=steam", "/store?q=elden%20ring&platform=steam"],
    ["/a/../checkout", "/checkout"], // normalised, still on our site
  ])("allows the relative path %j", (next, want) => {
    expect(safeNext(next)).toBe(want);
  });

  it.each([
    null,
    undefined,
    "",
    "https://evil.example/login",
    "http://evil.example",
    "//evil.example/path", // protocol-relative: same scheme, other host
    "/\\evil.example", // backslash is treated like a slash by browsers
    "\\\\evil.example",
    "javascript:alert(1)",
    "data:text/html,hi",
    "evil.example/checkout", // not starting with /
    "/\tevil", // control characters / whitespace
    " /checkout",
    "/login", // would loop back to the login page
    "/register?next=/checkout",
  ])("rejects %j -> /", (next) => {
    expect(safeNext(next)).toBe("/");
  });

  it("builds a login link that round-trips", () => {
    const href = loginHref("/checkout?step=2");
    expect(href).toBe("/login?next=%2Fcheckout%3Fstep%3D2");
    expect(safeNext(new URL(href, "https://x.test").searchParams.get("next"))).toBe("/checkout?step=2");
  });
});
