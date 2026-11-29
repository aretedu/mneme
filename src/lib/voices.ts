import type { Api, Character, Voice } from "./api";

let voicesCache: Promise<{ voices: Voice[]; characters: Character[] }> | null = null;

export function loadVoices(api: Api, fresh = false) {
  if (fresh || !voicesCache) {
    voicesCache = Promise.all([api.audio.voices(), api.audio.characters()])
      .then(([v, characters]) => ({ voices: v.voices, characters }))
      .catch((e) => {
        voicesCache = null;
        throw e;
      });
  }
  return voicesCache;
}
