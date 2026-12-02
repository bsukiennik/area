import 'package:material_ui/material_ui.dart';

import 'models/graph.dart';
import 'widgets/graph_edges_painter.dart';
import 'widgets/graph_node_card.dart';

void main() {
  runApp(const MyApp());
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Graph Builder (Flutter)',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xFF2563EB)),
        scaffoldBackgroundColor: const Color(0xFFE2E8F0),
      ),
      home: const GraphBuilderPage(),
    );
  }
}

class GraphBuilderPage extends StatefulWidget {
  const GraphBuilderPage({super.key});

  @override
  State<GraphBuilderPage> createState() => _GraphBuilderPageState();
}

class _GraphBuilderPageState extends State<GraphBuilderPage> {
  List<GraphNode> _nodes = const [
    GraphNode(id: 'node-start', label: 'Node 1', position: Offset(28, 110)),
  ];
  List<GraphEdge> _edges = const [];
  bool _linkMode = false;
  String? _linkSourceId;
  int _nextId = 1;

  String _newId(String prefix) => '$prefix-${_nextId++}';

  void _addNode() {
    setState(() {
      final count = _nodes.length;
      _nodes = [
        ..._nodes,
        GraphNode(
          id: _newId('node'),
          label: 'Node ${count + 1}',
          position: Offset(28 + (count % 2) * 180, 110 + (count ~/ 2) * 96),
        ),
      ];
    });
  }

  void _moveNode(String id, Offset delta) {
    setState(() {
      _nodes = [
        for (final node in _nodes)
          node.id == id
              ? node.copyWith(position: node.position + delta)
              : node,
      ];
    });
  }

  void _renameNode(String id, String label) {
    setState(() {
      _nodes = [
        for (final node in _nodes)
          node.id == id ? node.copyWith(label: label) : node,
      ];
    });
  }

  void _deleteNode(String id) {
    setState(() {
      _nodes = _nodes.where((node) => node.id != id).toList();
      _edges = _edges
          .where((edge) => edge.source != id && edge.target != id)
          .toList();
      if (_linkSourceId == id) _linkSourceId = null;
    });
  }

  void _deleteEdge(String id) {
    setState(() {
      _edges = _edges.where((edge) => edge.id != id).toList();
    });
  }

  void _pickNode(String id) {
    final source = _linkSourceId;
    if (source == null) {
      setState(() => _linkSourceId = id);
      return;
    }
    if (source == id) {
      setState(() => _linkSourceId = null);
      return;
    }
    setState(() {
      if (!hasEdge(_edges, source, id)) {
        _edges = [
          ..._edges,
          GraphEdge(id: _newId('edge'), source: source, target: id),
        ];
      }
      _linkSourceId = null;
      _linkMode = false;
    });
  }

  void _toggleLinkMode() {
    setState(() {
      _linkMode = !_linkMode;
      _linkSourceId = null;
    });
  }

  void _handleCanvasTap(Offset position) {
    for (final node in _nodes) {
      if (node.bounds.contains(position)) return;
    }

    final byId = {for (final node in _nodes) node.id: node};
    GraphEdge? closest;
    var closestDistance = 14.0;
    for (final edge in _edges) {
      final source = byId[edge.source];
      final target = byId[edge.target];
      if (source == null || target == null) continue;
      final distance = distanceToSegment(position, source.center, target.center);
      if (distance < closestDistance) {
        closestDistance = distance;
        closest = edge;
      }
    }
    if (closest != null) _deleteEdge(closest.id);
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        child: Column(
          children: [
            _buildHeader(),
            Expanded(
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 12),
                child: Container(
                  decoration: BoxDecoration(
                    color: const Color(0xFFF8FAFC),
                    border: Border.all(color: const Color(0xFFE2E8F0)),
                    borderRadius: BorderRadius.circular(16),
                  ),
                  clipBehavior: Clip.antiAlias,
                  child: _buildCanvas(),
                ),
              ),
            ),
            _buildToolbar(),
          ],
        ),
      ),
    );
  }

  Widget _buildHeader() {
    final String hint;
    if (_linkMode) {
      hint = _linkSourceId != null
          ? 'Now tap a second node to connect them.'
          : 'Tap a node to start a connection.';
    } else {
      hint = 'Drag the grey bar to move · edit the name · tap a line to delete it.';
    }

    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 16, 20, 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Graph Builder (Flutter)',
            style: TextStyle(
              fontSize: 22,
              fontWeight: FontWeight.w800,
              color: Color(0xFF0F172A),
            ),
          ),
          const SizedBox(height: 4),
          Text(
            hint,
            style: const TextStyle(fontSize: 12, color: Color(0xFF475569)),
          ),
        ],
      ),
    );
  }

  Widget _buildCanvas() {
    return GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTapUp: (details) => _handleCanvasTap(details.localPosition),
      child: Stack(
        fit: StackFit.expand,
        children: [
          CustomPaint(
            painter: GraphEdgesPainter(
              nodes: _nodes,
              edges: _edges,
              linkSourceId: _linkSourceId,
            ),
          ),
          if (_nodes.isEmpty)
            const Center(
              child: Text(
                'No nodes yet. Tap “Add node”.',
                style: TextStyle(color: Color(0xFF94A3B8)),
              ),
            ),
          for (final node in _nodes)
            GraphNodeCard(
              key: ValueKey(node.id),
              node: node,
              linkMode: _linkMode,
              isSource: _linkSourceId == node.id,
              onDrag: (delta) => _moveNode(node.id, delta),
              onLabelChanged: (label) => _renameNode(node.id, label),
              onDelete: () => _deleteNode(node.id),
              onPick: () => _pickNode(node.id),
            ),
        ],
      ),
    );
  }

  Widget _buildToolbar() {
    return Padding(
      padding: const EdgeInsets.all(16),
      child: Row(
        children: [
          Expanded(
            child: SizedBox(
              height: 48,
              child: ElevatedButton(
                onPressed: _addNode,
                style: ElevatedButton.styleFrom(
                  backgroundColor: const Color(0xFF0F172A),
                  foregroundColor: Colors.white,
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                ),
                child: const Text(
                  '+ Add node',
                  style: TextStyle(fontWeight: FontWeight.w700),
                ),
              ),
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: SizedBox(
              height: 48,
              child: OutlinedButton(
                onPressed: _toggleLinkMode,
                style: OutlinedButton.styleFrom(
                  backgroundColor:
                      _linkMode ? const Color(0xFF2563EB) : Colors.white,
                  foregroundColor:
                      _linkMode ? Colors.white : const Color(0xFF0F172A),
                  side: BorderSide(
                    color: _linkMode
                        ? const Color(0xFF2563EB)
                        : const Color(0xFFCBD5E1),
                  ),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(12),
                  ),
                ),
                child: Text(
                  _linkMode ? 'Cancel link' : 'Link nodes',
                  style: const TextStyle(fontWeight: FontWeight.w700),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
