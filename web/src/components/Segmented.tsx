import { useLayoutEffect, useRef, useState } from "react";

type Item<T extends string> = { id: T; label: string };

type Props<T extends string> = {
  items: Item<T>[];
  active: T | null;
  onSelect: (id: T) => void;
  label: string;
  className?: string;
};

export function Segmented<T extends string>({ items, active, onSelect, label, className }: Props<T>) {
  const refs = useRef<Partial<Record<T, HTMLButtonElement | null>>>({});
  const [pill, setPill] = useState({ left: 0, width: 0 });

  useLayoutEffect(() => {
    const update = () => {
      const el = active ? refs.current[active] : null;
      setPill(el ? { left: el.offsetLeft, width: el.offsetWidth } : { left: 0, width: 0 });
    };
    update();
    const observer = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(update);
    for (const el of Object.values<HTMLButtonElement | null | undefined>(refs.current)) if (el) observer?.observe(el);
    window.addEventListener("resize", update);
    return () => {
      observer?.disconnect();
      window.removeEventListener("resize", update);
    };
  }, [active, items]);

  return (
    <nav className={className ? `segmented ${className}` : "segmented"} aria-label={label}>
      <span className="segmented-pill" style={{ transform: `translateX(${pill.left}px)`, width: pill.width, opacity: pill.width ? 1 : 0 }} />
      {items.map((item) => (
        <button
          key={item.id}
          ref={(el) => {
            refs.current[item.id] = el;
          }}
          className={item.id === active ? "segmented-item active" : "segmented-item"}
          aria-current={item.id === active ? "page" : undefined}
          onClick={() => onSelect(item.id)}
        >
          {item.label}
        </button>
      ))}
    </nav>
  );
}
