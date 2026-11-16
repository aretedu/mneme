import type { Api } from "../lib/api";
import { linkProps, navigate, type LibrarySection } from "../lib/route";
import { Characters } from "./AudioPanel";
import { LibraryView } from "./LibraryView";
import { PluginsSection } from "./RegistryPage";
import { Segmented } from "./Segmented";

type Props = {
  api: Api;
  section: LibrarySection;
  onChanged: () => void;
};

export function LibraryPage({ api, section, onChanged }: Props) {
  return (
    <section className="stack library-page">
      <Segmented
        label="розділи бібліотеки"
        className="deck-tabs"
        items={[
          { id: "files", label: "файли" },
          { id: "characters", label: "персонажі" },
          { id: "plugins", label: "плагіни" },
        ]}
        active={section}
        onSelect={(next) => navigate({ page: "library", section: next })}
      />
      {section === "files" && <LibraryView api={api} onChanged={onChanged} />}
      {section === "characters" && (
        <div className="stack">
          <h2 className="section-title">персонажі</h2>
          <Characters api={api} />
          <p className="muted small">
            Більше персонажів — у <a {...linkProps({ page: "registry", section: "characters", q: "" })}>реєстрі</a>.
          </p>
        </div>
      )}
      {section === "plugins" && (
        <div className="stack">
          <h2 className="section-title">плагіни</h2>
          <p className="muted small">
            Встановлені плагіни доступні в редакторі карток. Нові можна знайти в{" "}
            <a {...linkProps({ page: "registry", section: "plugins", q: "" })}>реєстрі</a>.
          </p>
          <PluginsSection api={api} query="" installedOnly />
        </div>
      )}
    </section>
  );
}
