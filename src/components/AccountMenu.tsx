import { useEffect, useRef, useState } from "react";
import type { User } from "../lib/api";
import { initials } from "../lib/auth";
import { navigate } from "../lib/route";

type Props = {
  user: User;
  onSignOut: () => Promise<void>;
  onDelete: () => Promise<void>;
};

type Mode = "closed" | "open" | "confirm";

export function AccountMenu({ user, onSignOut, onDelete }: Props) {
  const [mode, setMode] = useState<Mode>("closed");
  const [busy, setBusy] = useState(false);
  const root = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (mode === "closed") return;
    const onPointer = (e: PointerEvent) => {
      if (root.current && !root.current.contains(e.target as Node)) setMode("closed");
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setMode("closed");
    };
    document.addEventListener("pointerdown", onPointer);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("pointerdown", onPointer);
      document.removeEventListener("keydown", onKey);
    };
  }, [mode]);

  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    try {
      await action();
    } finally {
      setBusy(false);
      setMode("closed");
    }
  };

  return (
    <div className="account" ref={root}>
      <button
        className="avatar-button"
        aria-haspopup="menu"
        aria-expanded={mode !== "closed"}
        title={user.displayName}
        onClick={() => setMode(mode === "closed" ? "open" : "closed")}
      >
        {user.avatarUrl ? (
          <img className="avatar" src={user.avatarUrl} alt="" referrerPolicy="no-referrer" />
        ) : (
          <span className="avatar">{initials(user.displayName)}</span>
        )}
      </button>
      {mode !== "closed" && (
        <div className="account-menu" role="menu">
          <p className="account-name">{user.displayName}</p>
          {mode === "confirm" ? (
            <>
              <p className="muted small">Видалити акаунт разом з усіма колодами і картками? Це незворотно.</p>
              <button className="link danger" role="menuitem" disabled={busy} onClick={() => void run(onDelete)}>
                так, видалити
              </button>
              <button className="link" role="menuitem" onClick={() => setMode("open")}>
                ні
              </button>
            </>
          ) : (
            <>
              <button
                className="link"
                role="menuitem"
                onClick={() => {
                  setMode("closed");
                  navigate({ page: "agents" });
                }}
              >
                ШІ-агенти
              </button>
              <button className="link" role="menuitem" disabled={busy} onClick={() => void run(onSignOut)}>
                вийти
              </button>
              <button className="link danger" role="menuitem" onClick={() => setMode("confirm")}>
                видалити акаунт
              </button>
            </>
          )}
        </div>
      )}
    </div>
  );
}
