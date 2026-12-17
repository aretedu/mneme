import { buildBrain } from "./brain";

self.onmessage = () => {
  const brain = buildBrain();
  self.postMessage(brain, {
    transfer: [brain.positions.buffer, brain.folds.buffer, brain.faces.buffer, brain.lifted.buffer, brain.normals.buffer, brain.paths.buffer],
  });
};
