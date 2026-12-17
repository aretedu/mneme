import { useEffect, useState } from "react";
import { ADMIN_TABS, parseVisitorKind, type AdminTab, type VisitorKind } from "./admin";

export type DeckTab = "cards" | "review" | "stats";
export type RegistrySection = "decks" | "plugins";
export type LibrarySection = "files" | "plugins";

export type Route =
  | { page: "home" }
  | { page: "decks"; folder: string | null }
  | { page: "deck"; deck: string; tab: DeckTab }
  | { page: "registry"; section: RegistrySection; q: string }
  | { page: "library"; section: LibrarySection }
  | { page: "shared"; token: string }
  | { page: "agents" }
  | { page: "assistant" }
  | { page: "reports"; id: string | null }
  | { page: "billing"; checkout: string | null }
  | { page: "fake-checkout"; checkout: string }
  | { page: "connect"; request: string | null; error: string | null }
  | { page: "admin"; q: string }
  | { page: "admin-user"; user: string; tab: AdminTab }
  | { page: "admin-visitors"; kind: VisitorKind; ip: string }
  | { page: "admin-visitor"; visitor: string };

const ID = "[0-9a-fA-F-]{36}";

export function parseRoute(pathname: string, search = ""): Route {
  const path = pathname.replace(/\/+$/, "") || "/";
  let m: RegExpExecArray | null;
  if ((m = new RegExp(`^/decks/f/(${ID})$`).exec(path))) return { page: "decks", folder: m[1]!.toLowerCase() };
  if ((m = new RegExp(`^/deck/(${ID})(?:/(cards|review|stats))?$`).exec(path))) {
    return { page: "deck", deck: m[1]!.toLowerCase(), tab: (m[2] as DeckTab | undefined) ?? "cards" };
  }
  if ((m = /^\/registry(?:\/(decks|plugins))?$/.exec(path))) {
    const q = new URLSearchParams(search).get("q") ?? "";
    return { page: "registry", section: (m[1] as RegistrySection | undefined) ?? "decks", q: q.slice(0, 100) };
  }
  if ((m = /^\/library(?:\/(files|plugins))?$/.exec(path))) {
    return { page: "library", section: (m[1] as LibrarySection | undefined) ?? "files" };
  }
  if ((m = /^\/shared\/([A-Za-z0-9_-]{20,128})$/.exec(path))) return { page: "shared", token: m[1]! };
  if ((m = /^\/connect\/([A-Za-z0-9]{16,64})$/.exec(path))) return { page: "connect", request: m[1]!, error: null };
  if (path === "/connect") {
    const params = new URLSearchParams(search);
    return { page: "connect", request: null, error: (params.get("error_description") || params.get("error") || "unknown").slice(0, 300) };
  }
  if (path === "/admin") return { page: "admin", q: (new URLSearchParams(search).get("q") ?? "").slice(0, 100) };
  if (path === "/admin/visitors") {
    const params = new URLSearchParams(search);
    return { page: "admin-visitors", kind: parseVisitorKind(params.get("kind")), ip: (params.get("ip") ?? "").slice(0, 64) };
  }
  if ((m = new RegExp(`^/admin/visitors/(${ID})$`).exec(path))) return { page: "admin-visitor", visitor: m[1]!.toLowerCase() };
  if ((m = new RegExp(`^/admin/u/(${ID})(?:/([a-z]+))?$`).exec(path))) {
    const tab = (m[2] ?? "overview") as AdminTab;
    if (ADMIN_TABS.includes(tab)) return { page: "admin-user", user: m[1]!.toLowerCase(), tab };
  }
  if (path === "/agents") return { page: "agents" };
  if (path === "/assistant") return { page: "assistant" };
  if (path === "/reports") {
    const id = new URLSearchParams(search).get("id");
    return { page: "reports", id: id && new RegExp(`^${ID}$`).test(id) ? id.toLowerCase() : null };
  }
  if (path === "/billing") {
    const checkout = new URLSearchParams(search).get("checkout");
    return { page: "billing", checkout: checkout && new RegExp(`^${ID}$`).test(checkout) ? checkout.toLowerCase() : null };
  }
  if ((m = new RegExp(`^/billing/fake-checkout/(${ID})$`).exec(path))) return { page: "fake-checkout", checkout: m[1]!.toLowerCase() };
  if (path === "/decks") return { page: "decks", folder: null };
  return { page: "home" };
}

export function formatRoute(route: Route): string {
  switch (route.page) {
    case "home":
      return "/";
    case "decks":
      return route.folder ? `/decks/f/${route.folder}` : "/decks";
    case "deck":
      return route.tab === "cards" ? `/deck/${route.deck}` : `/deck/${route.deck}/${route.tab}`;
    case "registry": {
      const base = route.section === "decks" ? "/registry" : `/registry/${route.section}`;
      return route.q ? `${base}?q=${encodeURIComponent(route.q)}` : base;
    }
    case "library":
      return route.section === "files" ? "/library" : `/library/${route.section}`;
    case "shared":
      return `/shared/${encodeURIComponent(route.token)}`;
    case "agents":
      return "/agents";
    case "assistant":
      return "/assistant";
    case "reports":
      return route.id ? `/reports?id=${route.id}` : "/reports";
    case "billing":
      return route.checkout ? `/billing?checkout=${route.checkout}` : "/billing";
    case "fake-checkout":
      return `/billing/fake-checkout/${route.checkout}`;
    case "connect":
      return route.request ? `/connect/${encodeURIComponent(route.request)}` : `/connect?error=${encodeURIComponent(route.error ?? "")}`;
    case "admin":
      return route.q ? `/admin?q=${encodeURIComponent(route.q)}` : "/admin";
    case "admin-user":
      return route.tab === "overview" ? `/admin/u/${route.user}` : `/admin/u/${route.user}/${route.tab}`;
    case "admin-visitors": {
      const params = new URLSearchParams();
      if (route.kind) params.set("kind", route.kind);
      if (route.ip) params.set("ip", route.ip);
      const query = params.toString();
      return query ? `/admin/visitors?${query}` : "/admin/visitors";
    }
    case "admin-visitor":
      return `/admin/visitors/${route.visitor}`;
  }
}

const listeners = new Set<() => void>();

let resetScroll = () => window.scrollTo({ top: 0 });

export function setScrollReset(reset: () => void) {
  resetScroll = reset;
}

export function navigate(route: Route, replace = false) {
  const url = formatRoute(route);
  if (url === window.location.pathname + window.location.search) return;
  if (replace) window.history.replaceState(null, "", url);
  else window.history.pushState(null, "", url);
  listeners.forEach((l) => l());
  if (!replace) resetScroll();
}

export function useRoute(): Route {
  const read = () => parseRoute(window.location.pathname, window.location.search);
  const [route, setRoute] = useState<Route>(read);
  useEffect(() => {
    const update = () => setRoute(read());
    listeners.add(update);
    window.addEventListener("popstate", update);
    return () => {
      listeners.delete(update);
      window.removeEventListener("popstate", update);
    };
  }, []);
  return route;
}

export function linkProps(route: Route) {
  return {
    href: formatRoute(route),
    onClick: (e: React.MouseEvent) => {
      if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      e.preventDefault();
      navigate(route);
    },
  };
}
