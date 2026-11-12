import { useEffect, useRef, type PointerEvent, type ReactNode } from "react";
import { motion, useMotionValue, useReducedMotion, useScroll, useSpring, useTransform } from "motion/react";
import { drumPose } from "../lib/drum";

const RADIUS_SHARE = 0.6;
const PERSPECTIVE = 1100;

function useViewportHeight() {
  const height = useMotionValue(typeof window === "undefined" ? 800 : window.innerHeight);
  useEffect(() => {
    const update = () => height.set(window.innerHeight);
    window.addEventListener("resize", update);
    return () => window.removeEventListener("resize", update);
  }, [height]);
  return height;
}

export function DrumItem({ children, flat = false }: { children: ReactNode; flat?: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  const reduce = useReducedMotion();
  const viewport = useViewportHeight();
  const { scrollYProgress } = useScroll({ target: ref, offset: ["center end", "center start"] });
  const pose = useTransform(() =>
    drumPose((0.5 - scrollYProgress.get()) * viewport.get(), viewport.get() * RADIUS_SHARE),
  );
  const rotateX = useTransform(() => pose.get().rotateX);
  const y = useTransform(() => pose.get().y);
  const z = useTransform(() => pose.get().z);
  const opacity = useTransform(() => pose.get().opacity);

  if (reduce || flat) return <div ref={ref}>{children}</div>;
  return (
    <motion.div ref={ref} style={{ rotateX, y, z, opacity, transformPerspective: PERSPECTIVE }}>
      {children}
    </motion.div>
  );
}

const SPRING = { stiffness: 260, damping: 26, mass: 0.6 };
const TILT = 6;

export function TiltSurface({ children, className }: { children: ReactNode; className?: string }) {
  const reduce = useReducedMotion();
  const tiltX = useSpring(0, SPRING);
  const tiltY = useSpring(0, SPRING);
  const lift = useSpring(0, SPRING);
  const scale = useTransform(lift, [0, 1], [1, 1.018]);

  const onMove = (e: PointerEvent<HTMLDivElement>) => {
    if (e.pointerType !== "mouse") return;
    const box = e.currentTarget.getBoundingClientRect();
    const px = (e.clientX - box.left) / box.width;
    const py = (e.clientY - box.top) / box.height;
    e.currentTarget.style.setProperty("--mx", `${px * 100}%`);
    e.currentTarget.style.setProperty("--my", `${py * 100}%`);
    if (reduce) return;
    tiltY.set((px - 0.5) * 2 * TILT);
    tiltX.set(-(py - 0.5) * 2 * TILT * 0.7);
    lift.set(1);
  };
  const onLeave = () => {
    tiltX.set(0);
    tiltY.set(0);
    lift.set(0);
  };

  return (
    <motion.div
      className={className}
      onPointerMove={onMove}
      onPointerLeave={onLeave}
      style={reduce ? undefined : { rotateX: tiltX, rotateY: tiltY, scale, transformPerspective: 900 }}
    >
      {children}
    </motion.div>
  );
}
