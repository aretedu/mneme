import { describe, expect, it } from "vitest";
import type { BillingOverview, Subscription } from "./api";
import { failureText, formatPrice, testCardNote, isUpgrade, multiplier, planAction, salesOpen, yearSaving } from "./billing";

const limits = { storageBytes: 1, aiDailyMicros: 1 };

function overview(sub: Partial<Subscription> | null): BillingOverview {
  return {
    plan: sub ? (sub.plan ?? "plus") : "free",
    limits,
    method: sub ? "Visa •••• 4242" : null,
    lastPayment: null,
    subscription: sub
      ? {
          plan: "plus",
          period: "month",
          status: "active",
          periodStart: "2026-12-01T00:00:00Z",
          periodEnd: "2027-01-01T00:00:00Z",
          cancelAtPeriodEnd: false,
          next: null,
          retryAt: null,
          retries: 0,
          ...sub,
        }
      : null,
  };
}

describe("billing", () => {
  it("formats prices in minor units", () => {
    expect(formatPrice(100, "USD")).toMatch(/1/);
    expect(formatPrice(450, "USD")).toMatch(/4,50/);
  });

  it("mirrors the server upgrade rule", () => {
    expect(isUpgrade("plus", "month", "pro", "month")).toBe(true);
    expect(isUpgrade("plus", "month", "plus", "year")).toBe(true);
    expect(isUpgrade("plus", "year", "pro", "month")).toBe(false);
    expect(isUpgrade("pro", "month", "plus", "year")).toBe(false);
  });

  it.each([
    [null, "free", "month", "current"],
    [null, "pro", "year", "checkout"],
    [{}, "plus", "month", "current"],
    [{}, "pro", "month", "checkout"],
    [{ plan: "pro" as const }, "plus", "month", "schedule"],
    [{ plan: "pro" as const, next: { plan: "plus" as const, period: "month" as const } }, "plus", "month", "scheduled"],
    [{}, "free", "month", "cancel"],
    [{ cancelAtPeriodEnd: true }, "free", "month", "scheduled"],
    [{ status: "past_due" as const }, "plus", "month", "checkout"],
    [{ status: "past_due" as const }, "free", "month", "cancel"],
  ] as const)("action for %j → %s %s", (sub, plan, period, kind) => {
    expect(planAction(overview(sub), plan, period).kind).toBe(kind);
  });

  it("describes multipliers, savings and failures", () => {
    expect(multiplier(300, 100)).toBe("×3");
    expect(multiplier(100, 100)).toBe("");
    expect(yearSaving(100, 1000)).toBe(17);
    expect(failureText("card_declined")).toContain("відхилив");
    expect(failureText("weird")).toContain("weird");
    expect(testCardNote("4000000000000341", "x")).toContain("продовження");
    expect(testCardNote("1", "fallback")).toBe("fallback");
  });

  it("sells nothing while there is no payment provider", () => {
    expect(salesOpen("none")).toBe(false);
    expect(salesOpen("fake")).toBe(true);
    expect(planAction(overview(null), "pro", "month", false)).toEqual({ kind: "closed" });
    expect(planAction(overview(null), "free", "month", false)).toEqual({ kind: "current" });
    expect(planAction(overview({ plan: "pro" }), "plus", "month", false)).toEqual({ kind: "closed" });
    expect(planAction(overview({ plan: "plus" }), "free", "month", false)).toEqual({ kind: "cancel" });
  });
});
