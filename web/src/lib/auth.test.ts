import { describe, expect, it } from "vitest";
import { authErrorMessage, initials, withoutAuthError } from "./auth";

describe("auth helpers", () => {
  it("maps auth errors from the callback redirect", () => {
    expect(authErrorMessage("")).toBeNull();
    expect(authErrorMessage("?auth_error=cancelled")).toBe("Вхід скасовано.");
    expect(authErrorMessage("?auth_error=weird")).toBe("Не вдалося увійти, спробуйте пізніше.");
  });

  it("drops only the auth error from the url", () => {
    expect(withoutAuthError("/?auth_error=expired")).toBe("/");
    expect(withoutAuthError("/decks?auth_error=x&tab=1#top")).toBe("/decks?tab=1#top");
  });

  it("builds initials", () => {
    expect(initials("Ada Lovelace")).toBe("AL");
    expect(initials("  ада  ")).toBe("А");
    expect(initials("Ada Byron King Lovelace")).toBe("AB");
    expect(initials("")).toBe("?");
  });
});
