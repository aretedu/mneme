import type { BillingOverview, BillingPeriod, PlanId } from "./api";

const NAMES: Record<PlanId, string> = { free: "Безкоштовний", plus: "Plus", pro: "Pro" };
const RANK: Record<PlanId, number> = { free: 0, plus: 1, pro: 2 };
const PERIOD_RANK: Record<BillingPeriod, number> = { month: 0, year: 1 };
const FAILURES: Record<string, string> = {
  card_declined: "банк відхилив картку",
  insufficient_funds: "на картці недостатньо коштів",
};

export function planName(plan: PlanId): string {
  return NAMES[plan];
}

export function periodLabel(period: BillingPeriod): string {
  return period === "year" ? "рік" : "місяць";
}

export function formatPrice(cents: number, currency: string): string {
  return new Intl.NumberFormat("uk-UA", { style: "currency", currency, currencyDisplay: "narrowSymbol", minimumFractionDigits: cents % 100 === 0 ? 0 : 2 }).format(cents / 100);
}

const TEST_CARDS: Record<string, string> = {
  "4242424242424242": "оплата й продовження проходять",
  "4000000000000341": "оплата проходить, продовження відхиляються",
  "4000000000009995": "відмова: недостатньо коштів",
  "4000000000000002": "відмова банку",
};

export function testCardNote(number: string, fallback: string): string {
  return TEST_CARDS[number] ?? fallback;
}

export function failureText(code: string): string {
  return FAILURES[code] ?? (code ? `оплата не пройшла (${code})` : "оплата не пройшла");
}

export function isUpgrade(fromPlan: PlanId, fromPeriod: BillingPeriod, toPlan: PlanId, toPeriod: BillingPeriod): boolean {
  if (RANK[toPlan] > RANK[fromPlan]) return PERIOD_RANK[toPeriod] >= PERIOD_RANK[fromPeriod];
  return toPlan === fromPlan && PERIOD_RANK[toPeriod] > PERIOD_RANK[fromPeriod];
}

export type PlanAction =
  | { kind: "current" }
  | { kind: "scheduled" }
  | { kind: "checkout" }
  | { kind: "schedule" }
  | { kind: "cancel" }
  | { kind: "closed" };

export function salesOpen(provider: string): boolean {
  return provider !== "none";
}

export function planAction(overview: BillingOverview, plan: PlanId, period: BillingPeriod, selling = true): PlanAction {
  const action = openPlanAction(overview, plan, period);
  return !selling && (action.kind === "checkout" || action.kind === "schedule") ? { kind: "closed" } : action;
}

function openPlanAction(overview: BillingOverview, plan: PlanId, period: BillingPeriod): PlanAction {
  const sub = overview.subscription;
  if (!sub) return plan === "free" ? { kind: "current" } : { kind: "checkout" };
  if (sub.status === "past_due") return plan === "free" ? { kind: "cancel" } : { kind: "checkout" };
  if (plan === "free") return sub.cancelAtPeriodEnd ? { kind: "scheduled" } : { kind: "cancel" };
  if (sub.plan === plan && sub.period === period) return { kind: "current" };
  if (sub.next && sub.next.plan === plan && sub.next.period === period) return { kind: "scheduled" };
  return isUpgrade(sub.plan, sub.period, plan, period) ? { kind: "checkout" } : { kind: "schedule" };
}

export function multiplier(value: number, base: number): string {
  if (base <= 0 || value <= base) return "";
  const times = value / base;
  return `×${Number.isInteger(times) ? times : times.toFixed(1)}`;
}

export function yearSaving(month: number, year: number): number {
  if (month <= 0 || year <= 0) return 0;
  return Math.max(0, Math.round((1 - year / (month * 12)) * 100));
}
