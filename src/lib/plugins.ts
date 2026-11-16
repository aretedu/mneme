import { useEffect, useState } from "react";
import type { Api, PluginManifest } from "./api";

let cache: Promise<PluginManifest[]> | null = null;

export function loadPlugins(api: Api): Promise<PluginManifest[]> {
  cache ??= api.plugins.list().catch((e) => {
    cache = null;
    throw e;
  });
  return cache;
}

export function invalidatePlugins() {
  cache = null;
}

export function usePlugins(api: Api): PluginManifest[] {
  const [plugins, setPlugins] = useState<PluginManifest[]>([]);
  useEffect(() => {
    let cancelled = false;
    loadPlugins(api)
      .then((list) => !cancelled && setPlugins(list.filter((p) => p.installed !== false)))
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [api]);
  return plugins;
}
