import 'package:flutter/widgets.dart';

import '../models/graph.dart';

class GraphEdgesPainter extends CustomPainter {
  GraphEdgesPainter({required this.nodes, required this.edges, this.linkSourceId});

  final List<GraphNode> nodes;
  final List<GraphEdge> edges;
  final String? linkSourceId;

  @override
  void paint(Canvas canvas, Size size) {
    final byId = {for (final node in nodes) node.id: node};

    for (final edge in edges) {
      final source = byId[edge.source];
      final target = byId[edge.target];
      if (source == null || target == null) continue;

      final active =
          linkSourceId == edge.source || linkSourceId == edge.target;
      final paint = Paint()
        ..color = active ? const Color(0xFF2563EB) : const Color(0xFF94A3B8)
        ..strokeWidth = 3
        ..strokeCap = StrokeCap.round;

      canvas.drawLine(source.center, target.center, paint);
    }
  }

  @override
  bool shouldRepaint(covariant GraphEdgesPainter oldDelegate) => true;
}
