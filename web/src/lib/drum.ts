export type DrumPose = {
  rotateX: number;
  y: number;
  z: number;
  opacity: number;
};

export const MAX_ANGLE = 1.25;

export function drumPose(offset: number, radius: number): DrumPose {
  if (radius <= 0) return { rotateX: 0, y: 0, z: 0, opacity: 1 };
  const theta = Math.max(-MAX_ANGLE, Math.min(MAX_ANGLE, offset / radius));
  const share = Math.abs(theta) / MAX_ANGLE;
  return {
    rotateX: (-theta * 180) / Math.PI,
    y: radius * Math.sin(theta) - offset,
    z: radius * (Math.cos(theta) - 1),
    opacity: 1 - share * share * 0.85,
  };
}
