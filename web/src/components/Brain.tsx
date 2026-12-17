import { useEffect, useRef } from "react";
import { buildBrain, type Brain as Geometry } from "../lib/brain";

type Impulse = { path: number; forward: boolean; at: number; travelled: number; budget: number; stuck: boolean; x: number; y: number; z: number };
type Wave = { x: number; y: number; z: number; at: number };

const YAW = -1.25;
const PITCH = 0.32;
const DIST = 5;
const FOCAL = 3.7;
const NEAR = DIST - 1.6;
const FAR = DIST + 1.6;
const SPEED = 0.3;
const CROWD = 0.5;
const LIGHT = (() => {
  const v = [-0.45, 0.7, 0.55];
  const l = Math.hypot(v[0]!, v[1]!, v[2]!);
  return v.map((c) => c / l);
})();

const SURFACE_VERTEX = `#version 300 es
in vec3 aPos;
in float aFold;
uniform mat3 uRot;
uniform vec4 uProj;
out vec3 vView;
out vec3 vModel;
out float vFold;
void main() {
  vec3 p = uRot * aPos;
  p.z -= ${DIST.toFixed(1)};
  vView = p;
  vModel = aPos;
  vFold = aFold;
  gl_Position = vec4(p.x * uProj.x, p.y * uProj.y, p.z * uProj.z + uProj.w, -p.z);
}`;

const SURFACE_FRAGMENT = `#version 300 es
precision highp float;
in vec3 vView;
in vec3 vModel;
in float vFold;
uniform vec3 uLight;
uniform vec4 uWave;
uniform float uWaveAmp;
out vec4 outColor;
void main() {
  vec3 n = normalize(cross(dFdx(vView), dFdy(vView)));
  float lit = max(dot(n, uLight), 0.0);
  float rim = 1.0 - max(dot(n, normalize(-vView)), 0.0);
  vec3 color = mix(vec3(0.78, 0.84, 0.97), vec3(1.0), 0.3 + 0.7 * lit);
  color = mix(color, vec3(0.6, 0.7, 0.95), (1.0 - vFold) * 0.35);
  color = mix(color, vec3(0.0, 0.43, 1.0), rim * rim * 0.2);
  float ring = exp(-pow((distance(vModel, uWave.xyz) - uWave.w) / 0.07, 2.0)) * uWaveAmp;
  color = mix(color, vec3(0.0, 0.43, 1.0), ring * 0.25);
  outColor = vec4(color, 1.0);
}`;

const NET_VERTEX = `#version 300 es
in vec3 aPos;
in float aGlow;
uniform mat3 uRot;
uniform vec4 uProj;
uniform float uSize;
uniform vec3 uPointer;
uniform vec2 uView;
uniform vec4 uWave;
uniform float uWaveAmp;
out float vGlow;
void main() {
  vec3 p = uRot * aPos;
  p.z -= ${DIST.toFixed(1)};
  gl_Position = vec4(p.x * uProj.x, p.y * uProj.y, p.z * uProj.z + uProj.w, -p.z);
  vec2 px = (gl_Position.xy / gl_Position.w * vec2(0.5, -0.5) + 0.5) * uView;
  vec2 d = px - uPointer.xy;
  float hover = uPointer.z * 0.4 * exp(-dot(d, d) / 2400.0);
  float ring = exp(-pow((distance(aPos, uWave.xyz) - uWave.w) / 0.07, 2.0)) * uWaveAmp * 0.7;
  vGlow = max(aGlow, max(hover, ring));
  gl_PointSize = uSize * (1.0 + vGlow);
}`;

const NET_FRAGMENT = `#version 300 es
precision mediump float;
in float vGlow;
uniform float uBase;
uniform float uBoost;
uniform float uShape;
out vec4 outColor;
void main() {
  float a = clamp(uBase + vGlow * uBoost, 0.0, 1.0);
  if (uShape > 0.5) {
    float r = length(gl_PointCoord * 2.0 - 1.0);
    if (r > 1.0) discard;
    if (uShape > 1.5) a *= (1.0 - r) * (1.0 - r);
  }
  outColor = vec4(vec3(0.0, 0.43, 1.0) * a, a);
}`;

let pending: Promise<Geometry> | null = null;

function geometry(): Promise<Geometry> {
  pending ??= new Promise<Geometry>((resolve) => {
    try {
      const worker = new Worker(new URL("../lib/brain.worker.ts", import.meta.url), { type: "module" });
      worker.onmessage = (e: MessageEvent<Geometry>) => {
        worker.terminate();
        resolve(e.data);
      };
      worker.onerror = () => {
        worker.terminate();
        resolve(buildBrain());
      };
      worker.postMessage(null);
    } catch {
      resolve(buildBrain());
    }
  });
  return pending;
}

function program(gl: WebGL2RenderingContext, vertex: string, fragment: string) {
  const make = (type: number, source: string) => {
    const shader = gl.createShader(type)!;
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    return shader;
  };
  const p = gl.createProgram()!;
  gl.attachShader(p, make(gl.VERTEX_SHADER, vertex));
  gl.attachShader(p, make(gl.FRAGMENT_SHADER, fragment));
  gl.linkProgram(p);
  return p;
}

const smooth = (e0: number, e1: number, v: number) => {
  const t = Math.min(1, Math.max(0, (v - e0) / (e1 - e0)));
  return t * t * (3 - 2 * t);
};

function animate(el: HTMLCanvasElement, gl: WebGL2RenderingContext, brain: Geometry): () => void {
  const { positions, folds, faces, lifted, normals, paths, stride } = brain;
  const vertexCount = lifted.length / 3;
  const pathCount = paths.length / stride;
  const segs = stride - 1;

  const segLength = new Float32Array(pathCount * segs);
  const pathLength = new Float32Array(pathCount);
  const touching = new Map<number, number[]>();
  const links: number[] = [];
  for (let p = 0; p < pathCount; p++) {
    for (let k = 0; k < segs; k++) {
      const a = paths[p * stride + k]!;
      const b = paths[p * stride + k + 1]!;
      const len = Math.hypot(lifted[a * 3]! - lifted[b * 3]!, lifted[a * 3 + 1]! - lifted[b * 3 + 1]!, lifted[a * 3 + 2]! - lifted[b * 3 + 2]!);
      segLength[p * segs + k] = len;
      pathLength[p] = pathLength[p]! + len;
      links.push(a, b);
    }
    for (const end of [paths[p * stride]!, paths[p * stride + segs]!]) {
      const list = touching.get(end);
      if (list) list.push(p);
      else touching.set(end, [p]);
    }
  }
  const knots = Uint16Array.from(touching.keys());
  const vertexAt = (p: number, forward: boolean, k: number) => paths[p * stride + (forward ? k : segs - k)]!;
  const lengthAt = (p: number, forward: boolean, k: number) => segLength[p * segs + (forward ? k : segs - 1 - k)]!;

  const surface = program(gl, SURFACE_VERTEX, SURFACE_FRAGMENT);
  const net = program(gl, NET_VERTEX, NET_FRAGMENT);
  const at = (p: WebGLProgram, name: string) => gl.getUniformLocation(p, name);
  const u = {
    sRot: at(surface, "uRot"),
    sProj: at(surface, "uProj"),
    sLight: at(surface, "uLight"),
    sWave: at(surface, "uWave"),
    sWaveAmp: at(surface, "uWaveAmp"),
    nRot: at(net, "uRot"),
    nProj: at(net, "uProj"),
    nSize: at(net, "uSize"),
    nPointer: at(net, "uPointer"),
    nView: at(net, "uView"),
    nWave: at(net, "uWave"),
    nWaveAmp: at(net, "uWaveAmp"),
    nBase: at(net, "uBase"),
    nBoost: at(net, "uBoost"),
    nShape: at(net, "uShape"),
  };
  const buffers: WebGLBuffer[] = [];
  const buffer = (target: number, data: ArrayBufferView, usage: number = gl.STATIC_DRAW) => {
    const b = gl.createBuffer()!;
    buffers.push(b);
    gl.bindBuffer(target, b);
    gl.bufferData(target, data, usage);
    return b;
  };
  const attribute = (p: WebGLProgram, name: string, b: WebGLBuffer, size: number) => {
    const loc = gl.getAttribLocation(p, name);
    gl.bindBuffer(gl.ARRAY_BUFFER, b);
    gl.enableVertexAttribArray(loc);
    gl.vertexAttribPointer(loc, size, gl.FLOAT, false, 0, 0);
  };

  const glow = new Float32Array(vertexCount);
  const sparkPos = new Float32Array(64 * 3);
  const sparkGlow = new Float32Array(64);
  const surfacePos = buffer(gl.ARRAY_BUFFER, positions);
  const surfaceFold = buffer(gl.ARRAY_BUFFER, folds);
  const netPos = buffer(gl.ARRAY_BUFFER, lifted);
  const netGlow = buffer(gl.ARRAY_BUFFER, glow, gl.DYNAMIC_DRAW);
  const sparkPosBuffer = buffer(gl.ARRAY_BUFFER, sparkPos, gl.DYNAMIC_DRAW);
  const sparkGlowBuffer = buffer(gl.ARRAY_BUFFER, sparkGlow, gl.DYNAMIC_DRAW);

  const shell = gl.createVertexArray()!;
  gl.bindVertexArray(shell);
  attribute(surface, "aPos", surfacePos, 3);
  attribute(surface, "aFold", surfaceFold, 1);
  buffer(gl.ELEMENT_ARRAY_BUFFER, faces);
  const lines = gl.createVertexArray()!;
  gl.bindVertexArray(lines);
  attribute(net, "aPos", netPos, 3);
  attribute(net, "aGlow", netGlow, 1);
  buffer(gl.ELEMENT_ARRAY_BUFFER, Uint16Array.from(links));
  const dots = gl.createVertexArray()!;
  gl.bindVertexArray(dots);
  attribute(net, "aPos", netPos, 3);
  attribute(net, "aGlow", netGlow, 1);
  buffer(gl.ELEMENT_ARRAY_BUFFER, knots);
  const sparks = gl.createVertexArray()!;
  gl.bindVertexArray(sparks);
  attribute(net, "aPos", sparkPosBuffer, 3);
  attribute(net, "aGlow", sparkGlowBuffer, 1);
  gl.bindVertexArray(null);

  const rot = new Float32Array(9);
  const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const view = { yaw: YAW, pitch: PITCH, userYaw: 0, userPitch: 0 };
  const pointer = { x: 0, y: 0, px: 0, py: 0, inside: false };
  let drag: { x: number; y: number; moved: boolean } | null = null;
  let wave: Wave | null = null;
  let impulses: Impulse[] = [];
  let width = 0;
  let height = 0;
  let dpr = 1;
  let frame = 0;
  let running = false;
  let visible = true;
  let clock = 0;
  let last = performance.now();
  let spawnIn = 0.4;

  const resize = () => {
    dpr = Math.min(2, window.devicePixelRatio || 1);
    width = el.clientWidth;
    height = el.clientHeight;
    el.width = Math.max(1, Math.round(width * dpr));
    el.height = Math.max(1, Math.round(height * dpr));
  };

  const facing = (v: number) => {
    const x = lifted[v * 3]!;
    const y = lifted[v * 3 + 1]!;
    const z = lifted[v * 3 + 2]!;
    const vx = rot[0]! * x + rot[3]! * y + rot[6]! * z;
    const vy = rot[1]! * x + rot[4]! * y + rot[7]! * z;
    const vz = rot[2]! * x + rot[5]! * y + rot[8]! * z - DIST;
    const nx = normals[v * 3]!;
    const ny = normals[v * 3 + 1]!;
    const nz = normals[v * 3 + 2]!;
    const wx = rot[0]! * nx + rot[3]! * ny + rot[6]! * nz;
    const wy = rot[1]! * nx + rot[4]! * ny + rot[7]! * nz;
    const wz = rot[2]! * nx + rot[5]! * ny + rot[8]! * nz;
    return (wx * -vx + wy * -vy + wz * -vz) / Math.hypot(vx, vy, vz);
  };
  const screen = (v: number) => {
    const x = lifted[v * 3]!;
    const y = lifted[v * 3 + 1]!;
    const z = lifted[v * 3 + 2]!;
    const side = Math.min(width, height);
    const vx = rot[0]! * x + rot[3]! * y + rot[6]! * z;
    const vy = rot[1]! * x + rot[4]! * y + rot[7]! * z;
    const vz = rot[2]! * x + rot[5]! * y + rot[8]! * z - DIST;
    return { x: (((vx * FOCAL * side) / width / -vz) * 0.5 + 0.5) * width, y: (0.5 - ((vy * FOCAL * side) / height / -vz) * 0.5) * height };
  };

  const launch = (node: number, path: number, budget: number): Impulse => ({
    path,
    forward: paths[path * stride] === node,
    at: 0,
    travelled: 0,
    budget,
    stuck: false,
    x: lifted[node * 3]!,
    y: lifted[node * 3 + 1]!,
    z: lifted[node * 3 + 2]!,
  });
  const envelope = (imp: Impulse) => smooth(0, 0.2, imp.travelled) * smooth(imp.budget, imp.budget - 0.45, imp.travelled);
  const turn = (imp: Impulse, node: number) => {
    const prev = vertexAt(imp.path, imp.forward, segs - 1);
    let dx = lifted[node * 3]! - lifted[prev * 3]!;
    let dy = lifted[node * 3 + 1]! - lifted[prev * 3 + 1]!;
    let dz = lifted[node * 3 + 2]! - lifted[prev * 3 + 2]!;
    const l = Math.hypot(dx, dy, dz) || 1;
    dx /= l;
    dy /= l;
    dz /= l;
    let best = -1;
    let bestScore = -Infinity;
    for (const p of touching.get(node) ?? []) {
      if (p === imp.path) continue;
      const next = paths[p * stride] === node ? paths[p * stride + 1]! : paths[p * stride + segs - 1]!;
      let ex = lifted[next * 3]! - lifted[node * 3]!;
      let ey = lifted[next * 3 + 1]! - lifted[node * 3 + 1]!;
      let ez = lifted[next * 3 + 2]! - lifted[node * 3 + 2]!;
      const m = Math.hypot(ex, ey, ez) || 1;
      ex /= m;
      ey /= m;
      ez /= m;
      const straight = dx * ex + dy * ey + dz * ez;
      if (straight < 0) continue;
      const score = straight + Math.random() * 0.6;
      if (score > bestScore) {
        bestScore = score;
        best = p;
      }
    }
    return best;
  };
  const advance = (imp: Impulse, dt: number) => {
    const step = SPEED * dt;
    imp.travelled += step;
    if (imp.stuck) return;
    imp.at += step;
    while (imp.at >= pathLength[imp.path]!) {
      imp.at -= pathLength[imp.path]!;
      const node = vertexAt(imp.path, imp.forward, segs);
      const next = turn(imp, node);
      if (next < 0) {
        imp.stuck = true;
        imp.at = pathLength[imp.path]!;
        imp.budget = Math.min(imp.budget, imp.travelled + 0.45);
        break;
      }
      imp.forward = paths[next * stride] === node;
      imp.path = next;
    }
    const e = envelope(imp);
    let rest = imp.at;
    let k = 0;
    while (k < segs - 1 && rest > lengthAt(imp.path, imp.forward, k)) {
      rest -= lengthAt(imp.path, imp.forward, k);
      glow[vertexAt(imp.path, imp.forward, k + 1)] = Math.max(glow[vertexAt(imp.path, imp.forward, k + 1)]!, e);
      k++;
    }
    const a = vertexAt(imp.path, imp.forward, k);
    const b = vertexAt(imp.path, imp.forward, k + 1);
    const t = Math.min(1, rest / (lengthAt(imp.path, imp.forward, k) || 1));
    glow[a] = Math.max(glow[a]!, e);
    glow[b] = Math.max(glow[b]!, e * t);
    imp.x = lifted[a * 3]! + (lifted[b * 3]! - lifted[a * 3]!) * t;
    imp.y = lifted[a * 3 + 1]! + (lifted[b * 3 + 1]! - lifted[a * 3 + 1]!) * t;
    imp.z = lifted[a * 3 + 2]! + (lifted[b * 3 + 2]! - lifted[a * 3 + 2]!) * t;
  };
  const crowded = (v: number) =>
    impulses.some((imp) => Math.hypot(imp.x - lifted[v * 3]!, imp.y - lifted[v * 3 + 1]!, imp.z - lifted[v * 3 + 2]!) < CROWD);

  const render = (dt: number) => {
    clock += dt;
    const hover = pointer.inside && !drag;
    if (still) {
      view.yaw = YAW + view.userYaw;
      view.pitch = PITCH + view.userPitch;
    } else {
      const targetYaw = YAW + Math.sin(clock * 0.22) * 0.36 + view.userYaw + (hover ? pointer.x * 0.2 : 0);
      const targetPitch = PITCH + view.userPitch + (hover ? pointer.y * 0.12 : 0);
      const ease = drag ? 1 : Math.min(1, dt * 3);
      view.yaw += (targetYaw - view.yaw) * ease;
      view.pitch += (targetPitch - view.pitch) * ease;
    }
    const cy = Math.cos(view.yaw);
    const syaw = Math.sin(view.yaw);
    const cp = Math.cos(view.pitch);
    const sp = Math.sin(view.pitch);
    rot.set([cy, sp * syaw, -syaw * cp, 0, cp, sp, syaw, -sp * cy, cy * cp]);
    const side = Math.min(width, height);
    const dot = dpr * Math.min(1, Math.max(0.6, side / 480));
    const proj = [(FOCAL * side) / width, (FOCAL * side) / height, (FAR + NEAR) / (NEAR - FAR), (2 * FAR * NEAR) / (NEAR - FAR)] as const;
    const radius = wave ? (clock - wave.at) * 1.1 : 0;
    const strength = wave ? Math.max(0, 1 - radius / 2.2) : 0;
    if (wave && strength <= 0) wave = null;

    if (!still) {
      const fade = Math.exp(-dt * 2.2);
      for (let i = 0; i < vertexCount; i++) glow[i] = glow[i]! * fade;
      const limit = side < 420 ? 6 : 9;
      spawnIn -= dt;
      if (spawnIn <= 0 && impulses.length < limit) {
        spawnIn = 0.35 + Math.random() * 0.55;
        for (let attempt = 0; attempt < 16; attempt++) {
          const node = knots[Math.floor(Math.random() * knots.length)]!;
          if (facing(node) < 0.25 || crowded(node)) continue;
          const options = touching.get(node)!;
          impulses.push(launch(node, options[Math.floor(Math.random() * options.length)]!, 1.3 + Math.random() * 1.3));
          break;
        }
      }
      for (const imp of impulses) advance(imp, dt);
      impulses = impulses.filter((imp) => imp.travelled < imp.budget);
    }
    let sparkCount = 0;
    for (const imp of impulses) {
      if (sparkCount >= 64) break;
      sparkPos[sparkCount * 3] = imp.x;
      sparkPos[sparkCount * 3 + 1] = imp.y;
      sparkPos[sparkCount * 3 + 2] = imp.z;
      sparkGlow[sparkCount] = envelope(imp);
      sparkCount++;
    }

    gl.viewport(0, 0, el.width, el.height);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);

    gl.enable(gl.DEPTH_TEST);
    gl.depthMask(true);
    gl.enable(gl.CULL_FACE);
    gl.disable(gl.BLEND);
    gl.enable(gl.POLYGON_OFFSET_FILL);
    gl.polygonOffset(1.5, 3);
    gl.useProgram(surface);
    gl.uniformMatrix3fv(u.sRot, false, rot);
    gl.uniform4f(u.sProj, ...proj);
    gl.uniform3f(u.sLight, LIGHT[0]!, LIGHT[1]!, LIGHT[2]!);
    gl.uniform4f(u.sWave, wave?.x ?? 0, wave?.y ?? 0, wave?.z ?? 0, radius);
    gl.uniform1f(u.sWaveAmp, strength);
    gl.bindVertexArray(shell);
    gl.drawElements(gl.TRIANGLES, faces.length, gl.UNSIGNED_SHORT, 0);
    gl.disable(gl.POLYGON_OFFSET_FILL);

    gl.enable(gl.BLEND);
    gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
    gl.depthMask(false);
    gl.useProgram(net);
    gl.uniformMatrix3fv(u.nRot, false, rot);
    gl.uniform4f(u.nProj, ...proj);
    gl.uniform2f(u.nView, width, height);
    gl.uniform3f(u.nPointer, pointer.px, pointer.py, hover ? 1 : 0);
    gl.uniform4f(u.nWave, wave?.x ?? 0, wave?.y ?? 0, wave?.z ?? 0, radius);
    gl.uniform1f(u.nWaveAmp, strength);
    gl.bindBuffer(gl.ARRAY_BUFFER, netGlow);
    gl.bufferSubData(gl.ARRAY_BUFFER, 0, glow);
    gl.uniform1f(u.nShape, 0);
    gl.uniform1f(u.nBase, 0.12);
    gl.uniform1f(u.nBoost, 0.8);
    gl.bindVertexArray(lines);
    gl.drawElements(gl.LINES, links.length, gl.UNSIGNED_SHORT, 0);
    gl.uniform1f(u.nShape, 1);
    gl.uniform1f(u.nSize, 2 * dot);
    gl.uniform1f(u.nBase, 0.26);
    gl.uniform1f(u.nBoost, 0.6);
    gl.bindVertexArray(dots);
    gl.drawElements(gl.POINTS, knots.length, gl.UNSIGNED_SHORT, 0);

    if (sparkCount) {
      gl.uniform3f(u.nPointer, 0, 0, 0);
      gl.uniform1f(u.nWaveAmp, 0);
      gl.bindBuffer(gl.ARRAY_BUFFER, sparkPosBuffer);
      gl.bufferSubData(gl.ARRAY_BUFFER, 0, sparkPos, 0, sparkCount * 3);
      gl.bindBuffer(gl.ARRAY_BUFFER, sparkGlowBuffer);
      gl.bufferSubData(gl.ARRAY_BUFFER, 0, sparkGlow, 0, sparkCount);
      gl.bindVertexArray(sparks);
      gl.uniform1f(u.nShape, 2);
      gl.uniform1f(u.nSize, 18 * dot);
      gl.uniform1f(u.nBase, 0);
      gl.uniform1f(u.nBoost, 0.45);
      gl.drawArrays(gl.POINTS, 0, sparkCount);
      gl.uniform1f(u.nShape, 1);
      gl.uniform1f(u.nSize, 3 * dot);
      gl.uniform1f(u.nBoost, 1);
      gl.drawArrays(gl.POINTS, 0, sparkCount);
    }
    gl.bindVertexArray(null);
  };

  const loop = (now: number) => {
    const dt = Math.min(0.05, (now - last) / 1000);
    last = now;
    render(dt);
    if (visible && !still) frame = requestAnimationFrame(loop);
    else running = false;
  };
  const start = () => {
    if (running || still) return;
    running = true;
    last = performance.now();
    frame = requestAnimationFrame(loop);
  };

  const locate = (e: PointerEvent) => {
    const rect = el.getBoundingClientRect();
    return { x: e.clientX - rect.left, y: e.clientY - rect.top };
  };
  const move = (e: PointerEvent) => {
    const p = locate(e);
    pointer.px = p.x;
    pointer.py = p.y;
    pointer.x = (p.x / width - 0.5) * 2;
    pointer.y = (p.y / height - 0.5) * 2;
    pointer.inside = true;
    if (!drag) return;
    const dx = p.x - drag.x;
    const dy = p.y - drag.y;
    if (!drag.moved && Math.abs(dx) + Math.abs(dy) < 4) return;
    drag.moved = true;
    view.userYaw += dx * 0.01;
    view.userPitch = Math.max(-1.1, Math.min(1.1, view.userPitch + dy * 0.006));
    drag.x = p.x;
    drag.y = p.y;
    if (still) render(0);
  };
  const down = (e: PointerEvent) => {
    const p = locate(e);
    drag = { x: p.x, y: p.y, moved: false };
    el.setPointerCapture(e.pointerId);
    el.classList.add("dragging");
  };
  const up = (e: PointerEvent) => {
    const held = drag;
    drag = null;
    el.classList.remove("dragging");
    if (el.hasPointerCapture(e.pointerId)) el.releasePointerCapture(e.pointerId);
    if (!held || held.moved || still || e.type !== "pointerup") return;
    const p = locate(e);
    let best = -1;
    let bestD = 44 * 44;
    for (const v of knots) {
      if (facing(v) <= 0) continue;
      const s = screen(v);
      const d = (s.x - p.x) ** 2 + (s.y - p.y) ** 2;
      if (d < bestD) {
        bestD = d;
        best = v;
      }
    }
    if (best < 0) return;
    wave = { x: lifted[best * 3]!, y: lifted[best * 3 + 1]!, z: lifted[best * 3 + 2]!, at: clock };
    for (const path of (touching.get(best) ?? []).slice(0, 4)) impulses.push(launch(best, path, 0.9 + Math.random() * 0.6));
    impulses = impulses.slice(-24);
  };
  const leave = () => {
    pointer.inside = false;
  };

  resize();
  render(0);
  const sizes = new ResizeObserver(() => {
    resize();
    render(0);
  });
  sizes.observe(el);
  const watch = new IntersectionObserver(([entry]) => {
    visible = entry?.isIntersecting ?? true;
    if (visible) start();
  });
  watch.observe(el);
  el.addEventListener("pointermove", move);
  el.addEventListener("pointerdown", down);
  el.addEventListener("pointerup", up);
  el.addEventListener("pointercancel", up);
  el.addEventListener("pointerleave", leave);
  start();

  return () => {
    cancelAnimationFrame(frame);
    sizes.disconnect();
    watch.disconnect();
    el.removeEventListener("pointermove", move);
    el.removeEventListener("pointerdown", down);
    el.removeEventListener("pointerup", up);
    el.removeEventListener("pointercancel", up);
    el.removeEventListener("pointerleave", leave);
    for (const b of buffers) gl.deleteBuffer(b);
    for (const vao of [shell, lines, dots, sparks]) gl.deleteVertexArray(vao);
    gl.deleteProgram(surface);
    gl.deleteProgram(net);
  };
}

export function Brain({ className }: { className?: string }) {
  const canvas = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const el = canvas.current;
    const gl = el?.getContext("webgl2", { antialias: true, premultipliedAlpha: true, alpha: true });
    if (!el || !gl) return;
    let stop = () => {};
    let cancelled = false;
    void geometry().then((brain) => {
      if (cancelled) return;
      stop = animate(el, gl, brain);
      el.classList.add("ready");
    });
    return () => {
      cancelled = true;
      stop();
    };
  }, []);

  return <canvas ref={canvas} className={className ? `brain ${className}` : "brain"} aria-hidden />;
}
