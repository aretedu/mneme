import { useEffect, useState } from "react";

export type DeckTab = "cards" | "review" | "stats";
export type RegistrySection = "decks" | "plugins" | "characters";
export type LibrarySection = "files" | "characters" | "plugins";

export type Route =
  | { page: "home" }
  | { page: "decks"; folder: string | null }
  | { page: "deck"; deck: string; tab: DeckTab }
  | { page: "registry"; section: RegistrySection; q: string }
  | { page: "library"; section: LibrarySection }
  | { page: "shared"; token: string }
  | { page: "agents" }
  | { page: "connect"; request: string | null; error: string | null };

const ID = "[0-9a-fA-F-]{36}";

export function parseRoute(pathname: string, search = ""): Route {
  const path = pathname.replace(/\/+$/, "") || "/";
  let m: RegExpExecArray | null;
  if ((m = new RegExp(`^/decks/f/(${ID})$`).exec(path))) return { page: "decks", folder: m[1]!.toLowerCase() };
  if ((m = new RegExp(`^/deck/(${ID})(?:/(cards|review|stats))?$`).exec(path))) {
    return { page: "deck", deck: m[1]!.toLowerCase(), tab: (m[2] as DeckTab | undefined) ?? "cards" };
  }
  if ((m = /^\/registry(?:\/(decks|plugins|characters))?$/.exec(path))) {
    const q = new URLSearchParams(search).get("q") ?? "";
    return { page: "registry", section: (m[1] as RegistrySection | undefined) ?? "decks", q: q.slice(0, 100) };
  }
  if ((m = /^\/library(?:\/(files|characters|plugins))?$/.exec(path))) {
    return { page: "library", section: (m[1] as LibrarySection | undefined) ?? "files" };
  }
  if ((m = /^\/shared\/([A-Za-z0-9_-]{20,128})$/.exec(path))) return { page: "shared", token: m[1]! };
  if ((m = /^\/connect\/([A-Za-z0-9]{16,64})$/.exec(path))) return { page: "connect", request: m[1]!, error: null };
  if (path === "/connect") {
    const params = new URLSearchParams(search);
    return { page: "connect", request: null, error: (params.get("error_description") || params.get("error") || "unknown").slice(0, 300) };
  }
  if (path === "/agents") return { page: "agents" };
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
    case "connect":
      return route.request ? `/connect/${encodeURIComponent(route.request)}` : `/connect?error=${encodeURIComponent(route.error ?? "")}`;
  }
}

const listeners = new Set<() => void>();

export function navigate(route: Route, replace = false) {
  const url = formatRoute(route);
  if (url === window.location.pathname + window.location.search) return;
  if (replace) window.history.replaceState(null, "", url);
  else window.history.pushState(null, "", url);
  listeners.forEach((l) => l());
  if (!replace) window.scrollTo({ top: 0 });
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
