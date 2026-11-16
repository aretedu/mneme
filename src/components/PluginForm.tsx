import { useEffect, useState } from "react";
import type { Api, Character, Params, PluginField, PluginManifest, Voice } from "../lib/api";
import { CodeView, MathView } from "./DocView";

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

export function VoicePicker({ api, value, onChange, id }: { api: Api; value: string; onChange: (v: string) => void; id?: string }) {
  const [options, setOptions] = useState<{ voices: Voice[]; characters: Character[] } | null>(null);
  useEffect(() => {
    let cancelled = false;
    loadVoices(api)
      .then((o) => !cancelled && setOptions(o))
      .catch(() => !cancelled && setOptions({ voices: [], characters: [] }));
    return () => {
      cancelled = true;
    };
  }, [api]);
  return (
    <select id={id} className="field compact" value={value} onChange={(e) => onChange(e.target.value)}>
      <option value="">за мовою тексту</option>
      {options && options.characters.length > 0 && (
        <optgroup label="персонажі">
          {options.characters.map((c) => (
            <option key={c.id} value={`character:${c.id}`}>
              {c.name}
            </option>
          ))}
        </optgroup>
      )}
      {options && (
        <optgroup label="голоси">
          {options.voices.map((v) => (
            <option key={v.id} value={`voice:${v.id}`}>
              {v.name} · {v.language === "uk" ? "українська" : v.language === "en" ? "англійська" : v.language}
            </option>
          ))}
        </optgroup>
      )}
    </select>
  );
}

type Props = {
  api: Api;
  manifest: PluginManifest;
  params: Params;
  display: boolean;
  onSave: (params: Params) => void;
  onCancel: () => void;
  onRemove?: () => void;
};

export function PluginForm({ api, manifest, params, display, onSave, onCancel, onRemove }: Props) {
  const [values, setValues] = useState<Params>(params);
  const [error, setError] = useState<string | null>(null);
  const set = (name: string, value: unknown) => setValues((prev) => ({ ...prev, [name]: value }));

  const save = () => {
    for (const f of manifest.fields ?? []) {
      const v = values[f.name];
      if (f.required && (v === undefined || v === null || (typeof v === "string" && v.trim() === ""))) {
        setError(`заповніть «${f.label}»`);
        return;
      }
    }
    const out: Params = {};
    for (const f of manifest.fields ?? []) {
      const v = values[f.name];
      if (v === undefined || v === "") continue;
      out[f.name] = v;
    }
    onSave(out);
  };

  return (
    <div
      className="panel plugin-form"
      role="dialog"
      aria-label={manifest.name}
      onKeyDown={(e) => {
        if (e.key === "Escape") {
          e.stopPropagation();
          onCancel();
        }
        if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) {
          e.preventDefault();
          e.stopPropagation();
          save();
        }
      }}
    >
      <div className="plugin-form-head">
        <strong>{manifest.name}</strong>
        <span className="muted small">{manifest.description}</span>
      </div>
      {(manifest.fields ?? []).map((f, i) => (
        <Field key={f.name} api={api} field={f} value={values[f.name]} autoFocus={i === 0} onChange={(v) => set(f.name, v)} />
      ))}
      {manifest.id === "math" && typeof values.latex === "string" && values.latex.trim() !== "" && (
        <div className="plugin-preview">
          <MathView latex={values.latex} display={display} />
        </div>
      )}
      {manifest.id === "code" && typeof values.code === "string" && values.code !== "" && (
        <CodeView code={values.code} language={typeof values.language === "string" ? values.language : "plain"} />
      )}
      {error && <p className="form-error">{error}</p>}
      <div className="row">
        {onRemove && (
          <button type="button" className="link danger" onClick={onRemove}>
            прибрати
          </button>
        )}
        <span className="hint">ctrl + enter</span>
        <button type="button" className="ghost" onClick={onCancel}>
          скасувати
        </button>
        <button type="button" className="primary" onClick={save}>
          готово
        </button>
      </div>
    </div>
  );
}

function Field({ api, field, value, onChange, autoFocus }: { api: Api; field: PluginField; value: unknown; onChange: (v: unknown) => void; autoFocus: boolean }) {
  const id = `field-${field.name}`;
  const text = typeof value === "string" ? value : "";
  let input;
  if (field.widget === "voice") {
    input = <VoicePicker api={api} id={id} value={text} onChange={onChange} />;
  } else if (field.type === "enum") {
    input = (
      <select id={id} className="field compact" value={text || String(field.default ?? "")} onChange={(e) => onChange(e.target.value)}>
        {(field.values ?? []).map((v, i) => (
          <option key={v} value={v}>
            {field.labels?.[i] ?? v}
          </option>
        ))}
      </select>
    );
  } else if (field.type === "boolean") {
    return (
      <label className="check plugin-field">
        <input type="checkbox" checked={value === true} onChange={(e) => onChange(e.target.checked)} />
        <span>{field.label}</span>
      </label>
    );
  } else if (field.type === "integer" || field.type === "number") {
    input = (
      <input
        id={id}
        className="field compact"
        type="number"
        min={field.min}
        max={field.max}
        step={field.type === "integer" ? 1 : "any"}
        value={typeof value === "number" ? value : ""}
        onChange={(e) => onChange(e.target.value === "" ? undefined : Number(e.target.value))}
      />
    );
  } else if (field.type === "text") {
    input = (
      <textarea
        id={id}
        className={field.widget === "code" || field.widget === "latex" ? "field mono" : "field"}
        rows={field.widget === "code" ? 8 : 3}
        spellCheck={field.widget !== "code" && field.widget !== "latex"}
        value={text}
        maxLength={field.maxLength}
        autoFocus={autoFocus}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={(e) => {
          if (field.widget === "code" && e.key === "Tab") {
            e.preventDefault();
            const el = e.currentTarget;
            const start = el.selectionStart;
            const next = el.value.slice(0, start) + "\t" + el.value.slice(el.selectionEnd);
            onChange(next);
            requestAnimationFrame(() => {
              el.selectionStart = el.selectionEnd = start + 1;
            });
          }
        }}
      />
    );
  } else {
    input = <input id={id} className="field compact" value={text} maxLength={field.maxLength} autoFocus={autoFocus} onChange={(e) => onChange(e.target.value)} />;
  }
  return (
    <div className="plugin-field">
      <label htmlFor={id} className="small">
        {field.label}
        {field.required && " *"}
      </label>
      {input}
      {field.hint && <span className="hint">{field.hint}</span>}
    </div>
  );
}
