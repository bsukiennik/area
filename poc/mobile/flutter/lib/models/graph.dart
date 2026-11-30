import 'package:flutter/widgets.dart';

const double kNodeWidth = 150;
const double kNodeHeight = 64;

class GraphNode {
  const GraphNode({
    required this.id,
    required this.label,
    required this.position,
  });

  final String id;
  final String label;
  final Offset position;

  GraphNode copyWith({String? label, Offset? position}) {
    return GraphNode(
      id: id,
      label: label ?? this.label,
      position: position ?? this.position,
    );
  }

  Offset get center => position + const Offset(kNodeWidth / 2, kNodeHeight / 2);

  Rect get bounds => Rect.fromLTWH(position.dx, position.dy, kNodeWidth, kNodeHeight);
}

class GraphEdge {
  const GraphEdge({required this.id, required this.source, required this.target});

  final String id;
  final String source;
  final String target;
}

bool hasEdge(List<GraphEdge> edges, String a, String b) {
  return edges.any(
    (edge) =>
        (edge.source == a && edge.target == b) ||
        (edge.source == b && edge.target == a),
  );
}

double distanceToSegment(Offset point, Offset a, Offset b) {
  final ab = b - a;
  final lengthSquared = ab.dx * ab.dx + ab.dy * ab.dy;
  if (lengthSquared == 0) return (point - a).distance;

  final t = (((point - a).dx * ab.dx + (point - a).dy * ab.dy) / lengthSquared)
      .clamp(0.0, 1.0);
  final projection = a + ab * t;
  return (point - projection).distance;
}
