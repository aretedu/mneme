import { describe, expect, it } from "vitest";
import {
  actorLabel,
  browserLabel,
  countryLabel,
  dataSummary,
  eventLabel,
  folderPath,
  formatBytes,
  formatMicros,
  formatMoney,
  formatTime,
  num,
  parseData,
  parseDoc,
  percentOf,
  parseVisitorKind,
  primaryEmail,
  reasonProblem,
  referrerLabel,
  short,
} from "./admin";

const SELF = "0195f4d2-8b1e-7c3a-9f00-0000000000a1";

describe("admin helpers", () => {
  it("reads int64 values sent as strings", () => {
    expect(num("1234")).toBe(1234);
    expect(num(7)).toBe(7);
    expect(num("")).toBe(0);
    expect(num(undefined)).toBe(0);
    expect(num("nope")).toBe(0);
  });

  it("formats sizes, money and model cost", () => {
    expect(formatBytes("512")).toBe("512 Б");
    expect(formatBytes(1536)).toBe("1.5 КБ");
    expect(formatBytes(String(50 * 1024 * 1024))).toBe("50 МБ");
    expect(formatMicros("0")).toBe("$0");
    expect(formatMicros("2500")).toBe("$0.0025");
    expect(formatMicros("1250000")).toBe("$1.25");
    expect(formatMoney("19900", "UAH")).toBe("199.00 UAH");
  });

  it("caps percentages and survives a zero limit", () => {
    expect(percentOf("50", "200")).toBe(25);
    expect(percentOf("300", "200")).toBe(100);
    expect(percentOf("5", "0")).toBe(0);
  });

  it("shows a dash for missing or zero timestamps", () => {
    expect(formatTime(null)).toBe("—");
    expect(formatTime("1970-01-01T00:00:00Z")).toBe("—");
    expect(formatTime("2026-12-01T10:00:00Z", "UTC")).toContain("2026");
  });

  it("names actors relative to the viewed user", () => {
    expect(actorLabel("user", SELF, SELF)).toBe("сам");
    expect(actorLabel("agent", "assistant", SELF)).toBe("асистент");
    expect(actorLabel("agent", "0195f4d2-8b1e-7c3a-9f00-00000000ffff", SELF)).toBe("агент 0000ffff");
    expect(actorLabel("admin", "0195f4d2-8b1e-7c3a-9f00-00000000aaaa", SELF)).toBe("адмін 0000aaaa");
    expect(actorLabel("agent", "", SELF)).toBe("агент");
    expect(actorLabel("system", "", SELF)).toBe("система");
  });

  it("shortens only uuids, from the random tail", () => {
    expect(short(SELF)).toBe("000000a1");
    expect(short("2026-12-13")).toBe("2026-12-13");
  });

  it("labels known events and falls back to the kind", () => {
    expect(eventLabel("signed_in")).toBe("вхід");
    expect(eventLabel("something_new")).toBe("something new");
  });

  it("parses event data defensively", () => {
    expect(parseData('{"plan":"plus","n":2}')).toEqual({ plan: "plus", n: 2 });
    expect(parseData("[1]")).toEqual({});
    expect(parseData("{broken")).toEqual({});
    expect(dataSummary({ plan: "plus", empty: "", nested: { a: 1 } })).toBe('plan: plus · nested: {"a":1}');
  });

  it("parses card documents and rejects garbage", () => {
    expect(parseDoc('{"blocks":[]}')).toEqual({ blocks: [] });
    expect(parseDoc('{"x":1}')).toEqual({ blocks: [] });
    expect(parseDoc("nope")).toEqual({ blocks: [] });
  });

  it("checks the action reason length in runes", () => {
    expect(reasonProblem("  ab ")).not.toBeNull();
    expect(reasonProblem("спам")).toBeNull();
    expect(reasonProblem("я".repeat(501))).not.toBeNull();
  });

  it("builds folder paths and survives cycles", () => {
    const folders = [
      { id: "a", parentId: "", name: "мови", createdAt: null, updatedAt: null },
      { id: "b", parentId: "a", name: "польська", createdAt: null, updatedAt: null },
      { id: "c", parentId: "d", name: "x", createdAt: null, updatedAt: null },
      { id: "d", parentId: "c", name: "y", createdAt: null, updatedAt: null },
    ];
    expect(folderPath(folders, "b")).toBe("мови / польська");
    expect(folderPath(folders, "c")).toBe("y / x");
    expect(folderPath(folders, "zzz")).toBe("");
  });

  it("picks the first identity with an email", () => {
    expect(primaryEmail({ identities: [] })).toBe("");
    expect(
      primaryEmail({
        identities: [
          { provider: "google", subject: "1", email: "", createdAt: null, lastSignInAt: null },
          { provider: "google", subject: "2", email: "a@b.c", createdAt: null, lastSignInAt: null },
        ],
      }),
    ).toBe("a@b.c");
  });

  it("names browsers and systems from user agents", () => {
    expect(browserLabel("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36")).toBe(
      "Chrome · Linux",
    );
    expect(browserLabel("Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 Version/18.0 Safari/604.1")).toBe(
      "Safari · iOS",
    );
    expect(browserLabel("Mozilla/5.0 (Windows NT 10.0) Chrome/140.0 Safari/537.36 Edg/140.0")).toBe("Edge · Windows");
    expect(browserLabel("curl/8.10")).toBe("curl/8.10");
    expect(browserLabel("")).toBe("—");
  });

  it("labels countries, referrers and visitor kinds", () => {
    expect(countryLabel("UA")).toContain("(UA)");
    expect(countryLabel("T1")).toBe("T1");
    expect(countryLabel("")).toBe("—");
    expect(referrerLabel("")).toBe("напряму");
    expect(referrerLabel("https://www.google.com/")).toBe("www.google.com");
    expect(referrerLabel("https://t.me/channel")).toBe("t.me/channel");
    expect(parseVisitorKind("bots")).toBe("bots");
    expect(parseVisitorKind("admins")).toBe("");
    expect(parseVisitorKind(null)).toBe("");
  });
});
