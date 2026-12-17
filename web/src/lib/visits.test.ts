import { describe, expect, it } from "vitest";
import { createTracker, shouldTrack, type Beacon } from "./visits";

describe("page view beacon", () => {
  it("skips admin and service pages", () => {
    expect(shouldTrack("/")).toBe(true);
    expect(shouldTrack("/registry")).toBe(true);
    expect(shouldTrack("/administrator")).toBe(true);
    expect(shouldTrack("/admin")).toBe(false);
    expect(shouldTrack("/admin/visitors")).toBe(false);
    expect(shouldTrack("/billing/fake-checkout/x")).toBe(false);
  });

  it("sends each new path once and the referrer only first", () => {
    const sent: Beacon[] = [];
    const track = createTracker((b) => sent.push(b), "https://t.me/channel", false);

    track("/");
    track("/");
    track("/registry");
    track("/admin");
    track("/decks");

    expect(sent).toEqual([
      { path: "/", referrer: "https://t.me/channel", automated: false },
      { path: "/registry", referrer: "", automated: false },
      { path: "/decks", referrer: "", automated: false },
    ]);
  });

  it("marks automated browsers", () => {
    const sent: Beacon[] = [];
    createTracker((b) => sent.push(b), "", true)("/");
    expect(sent[0]?.automated).toBe(true);
  });
});
