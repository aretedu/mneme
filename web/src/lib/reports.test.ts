import { describe, expect, it } from "vitest";
import type { Report } from "./api";
import { severityLabel, sortReports } from "./reports";

const report = (id: string, createdAt: string, severity?: number): Report => ({
  id,
  userId: "u",
  kind: "ui_bug",
  status: "new",
  title: id,
  summary: "",
  context: { route: "ui_bug", tone: "neutral", aboutMneme: 1, hasTarget: 1, severity, page: { route: "/decks" } },
  createdAt,
  updatedAt: createdAt,
});

describe("reports", () => {
  it("labels severity levels and hides trivial ones", () => {
    expect(severityLabel(undefined)).toBeNull();
    expect(severityLabel(0.2)).toBeNull();
    expect(severityLabel(1.4)).toBe("незручно");
    expect(severityLabel(2.6)).toBe("блокує");
  });

  it("sorts by severity then by date", () => {
    const list = [report("a", "2026-12-01", 1), report("b", "2026-12-02", 3), report("c", "2026-12-03", 1)];
    expect(sortReports(list, "new").map((r) => r.id)).toEqual(["a", "b", "c"]);
    expect(sortReports(list, "severe").map((r) => r.id)).toEqual(["b", "c", "a"]);
  });
});
