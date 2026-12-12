import type { Api } from "../lib/api";
import { linkProps, navigate, type LibrarySection } from "../lib/route";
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
      <div className="page-head">
        <div className="page-title">
          <h1 className="section-title">Бібліотека</h1>
          <p className="muted small">Ваші файли й встановлені плагіни</p>
        </div>
      </div>
      <Segmented
        label="розділи бібліотеки"
        className="deck-tabs"
        items={[
          { id: "files", label: "файли" },
          { id: "plugins", label: "плагіни" },
        ]}
        active={section}
        onSelect={(next) => navigate({ page: "library", section: next })}
      />
      {section === "files" && <LibraryView api={api} onChanged={onChanged} />}
      {section === "plugins" && (
        <div className="stack">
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
