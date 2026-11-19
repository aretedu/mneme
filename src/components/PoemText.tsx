import { useEffect, useMemo, useState } from "react";
import type { Api, Association, Poem } from "../lib/api";
import { ACUTE, isVowel, needsStress, replaceInLine, segments, stanzasOf, stressedIndexes, stripStress, vowelIndexes, withStress, type Word } from "../lib/poetry";
import { Icon } from "./Modal";
import { PlayButton, type Player } from "./PoemSpeech";

type Props = {
  api: Api;
  poem: Poem;
  associations: Association[];
  player: Player;
  onSave: (patch: { text?: string }, autoStress?: boolean) => Promise<void>;
  onError: (e: unknown) => void;
};

type Picked = { line: number; word: Word };

export function PoemText({ api, poem, associations, player, onSave, onError }: Props) {
  const [marks, setMarks] = useState(true);
  const [picked, setPicked] = useState<Picked | null>(null);
  const [busy, setBusy] = useState(false);
  const stanzas = useMemo(() => stanzasOf(poem.text, poem.stanzaKeys), [poem.text, poem.stanzaKeys]);
  const pictured = useMemo(() => new Set(associations.filter((a) => !a.detached).flatMap((a) => range(a.lineStart, a.lineEnd))), [associations]);
  const missing = useMemo(() => stanzas.flatMap((s) => s.lines).reduce((n, l) => n + segments(l.text).filter((s) => s.word && needsStress(s.word.text)).length, 0), [stanzas]);

  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    try {
      await fn();
    } catch (e) {
      onError(e);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="stack poem-text">
      <div className="poem-toolbar">
        <PlayButton player={player} id="all" texts={stanzas.map((s) => s.lines.map((l) => l.text).join("\n"))} parts={stanzas.map((s) => `s${s.index}`)} label="прослухати весь вірш" />
        <label className="check small">
          <input type="checkbox" checked={marks} onChange={(e) => setMarks(e.target.checked)} /> показувати наголоси
        </label>
        {poem.language === "uk" && missing > 0 && (
          <button className="link small" disabled={busy} onClick={() => void run(() => onSave({}, true))}>
            розставити наголоси автоматично ({missing})
          </button>
        )}
      </div>
      {poem.language === "uk" && missing > 0 && <p className="muted small hint-line">Слова з пунктиром ще без наголосу. Натисніть на будь-яке слово, щоб поставити або змінити наголос.</p>}

      <div className="verse">
        {stanzas.map((s) => (
          <div key={s.index} className="stanza">
            <div className="stanza-tools">
              <PlayButton player={player} id={`stanza-${s.index}`} texts={[s.lines.map((l) => l.text).join("\n")]} parts={[`s${s.index}`]} label={`прослухати строфу ${s.index + 1}`} compact />
            </div>
            <div className="stanza-lines">
              {s.lines.map((line) => (
                <p key={line.index} className="verse-line">
                  {segments(line.text).map((seg, i) =>
                    seg.word ? (
                      <button
                        key={i}
                        type="button"
                        className={[
                          "verse-word",
                          needsStress(seg.word.text) ? "stress-missing" : "",
                          picked?.line === line.index && picked.word.start === seg.word.start ? "picked" : "",
                        ].join(" ")}
                        onClick={() => setPicked({ line: line.index, word: seg.word! })}
                      >
                        {marks ? seg.text : stripStress(seg.text)}
                      </button>
                    ) : (
                      <span key={i}>{seg.text}</span>
                    ),
                  )}
                  {pictured.has(line.index) && (
                    <span className="line-picture" title="до рядка є малюнок">
                      <Icon name="brush" size={14} />
                    </span>
                  )}
                </p>
              ))}
              {picked && s.lines.some((l) => l.index === picked.line) && (
                <StressPicker
                  api={api}
                  word={picked.word.text}
                  busy={busy}
                  onClose={() => setPicked(null)}
                  onPick={(next) =>
                    void run(async () => {
                      await onSave({ text: replaceInLine(poem.text, picked.line, picked.word.start, picked.word.end, next) });
                      setPicked(null);
                    })
                  }
                />
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

function StressPicker({ api, word, busy, onPick, onClose }: { api: Api; word: string; busy: boolean; onPick: (word: string) => void; onClose: () => void }) {
  const [known, setKnown] = useState<number[][]>([]);
  const plain = stripStress(word);
  const current = stressedIndexes(word);
  const vowels = vowelIndexes(word);

  useEffect(() => {
    let cancelled = false;
    const key = plain.toLowerCase().replace(/[’ʼ`‘]/g, "'");
    api.poetry
      .lookup([plain])
      .then((found) => !cancelled && setKnown(found[key] ?? []))
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [api, plain]);

  const chars = Array.from(plain);
  return (
    <div className="stress-picker panel" role="dialog" aria-label={`наголос у слові ${plain}`}>
      <div className="stress-head">
        <span className="small muted">наголос у слові</span>
        <button className="icon-button" aria-label="закрити" onClick={onClose}>
          <Icon name="close" size={14} />
        </button>
      </div>
      {vowels.length === 0 ? (
        <p className="small muted">У слові немає голосних.</p>
      ) : (
        <div className="stress-options">
          {vowels.map((v) => {
            const fromDictionary = known.some((k) => k.includes(v));
            const active = current.includes(v);
            return (
              <button key={v} type="button" disabled={busy} className={["stress-option", active ? "active" : "", fromDictionary ? "known" : ""].join(" ")} onClick={() => onPick(withStress(plain, [v]))}>
                <span>
                  {chars.map((ch, i) => (
                    <span key={i} className={i === v ? "stress-vowel" : undefined}>
                      {ch}
                      {i === v && isVowel(ch) ? ACUTE : ""}
                    </span>
                  ))}
                </span>
                {fromDictionary && <span className="stress-tag">словник</span>}
              </button>
            );
          })}
          {current.length > 0 && (
            <button type="button" className="link small" disabled={busy} onClick={() => onPick(plain)}>
              прибрати наголос
            </button>
          )}
        </div>
      )}
    </div>
  );
}

function range(a: number, b: number): number[] {
  return Array.from({ length: b - a + 1 }, (_, i) => a + i);
}
