export const NODE_WIDTH = 150;
export const NODE_HEIGHT = 64;

let idCounter = 0;

export function makeId(prefix) {
  idCounter += 1;
  return `${prefix}-${Date.now().toString(36)}-${idCounter}`;
}

export function getNodeCenter(node) {
  return {
    x: node.position.x + NODE_WIDTH / 2,
    y: node.position.y + NODE_HEIGHT / 2,
  };
}

export function getEdgeGeometry(source, target) {
  const from = getNodeCenter(source);
  const to = getNodeCenter(target);
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  const length = Math.hypot(dx, dy);
  const angle = (Math.atan2(dy, dx) * 180) / Math.PI;

  return {
    left: (from.x + to.x) / 2 - length / 2,
    top: (from.y + to.y) / 2,
    width: length,
    angle,
  };
}

export function hasEdge(edges, source, target) {
  return edges.some(
    (edge) =>
      (edge.source === source && edge.target === target) ||
      (edge.source === target && edge.target === source),
  );
}
