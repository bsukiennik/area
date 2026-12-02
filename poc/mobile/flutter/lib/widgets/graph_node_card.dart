import 'package:material_ui/material_ui.dart';

import '../models/graph.dart';

class GraphNodeCard extends StatefulWidget {
  const GraphNodeCard({
    super.key,
    required this.node,
    required this.linkMode,
    required this.isSource,
    required this.onDrag,
    required this.onLabelChanged,
    required this.onDelete,
    required this.onPick,
  });

  final GraphNode node;
  final bool linkMode;
  final bool isSource;
  final ValueChanged<Offset> onDrag;
  final ValueChanged<String> onLabelChanged;
  final VoidCallback onDelete;
  final VoidCallback onPick;

  @override
  State<GraphNodeCard> createState() => _GraphNodeCardState();
}

class _GraphNodeCardState extends State<GraphNodeCard> {
  late final TextEditingController _controller;

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(text: widget.node.label);
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Positioned(
      left: widget.node.position.dx,
      top: widget.node.position.dy,
      width: kNodeWidth,
      height: kNodeHeight,
      child: Container(
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: widget.isSource
                ? const Color(0xFF2563EB)
                : const Color(0xFFCBD5E1),
            width: widget.isSource ? 2 : 1,
          ),
          boxShadow: const [
            BoxShadow(
              color: Color(0x1F0F172A),
              blurRadius: 6,
              offset: Offset(0, 2),
            ),
          ],
        ),
        clipBehavior: Clip.antiAlias,
        child: widget.linkMode ? _buildLinkBody() : _buildEditBody(),
      ),
    );
  }

  Widget _buildLinkBody() {
    return GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: widget.onPick,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Container(
            height: 28,
            color: const Color(0xFFF1F5F9),
            alignment: Alignment.centerLeft,
            padding: const EdgeInsets.symmetric(horizontal: 10),
            child: Text(
              widget.isSource ? 'Select a target…' : 'Tap to link',
              style: const TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: Color(0xFF2563EB),
              ),
            ),
          ),
          Expanded(
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12),
              child: Align(
                alignment: Alignment.centerLeft,
                child: Text(
                  widget.node.label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w600,
                    color: Color(0xFF0F172A),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildEditBody() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GestureDetector(
          behavior: HitTestBehavior.opaque,
          onPanUpdate: (details) => widget.onDrag(details.delta),
          child: Container(
            height: 28,
            color: const Color(0xFFF1F5F9),
            child: Row(
              children: [
                const SizedBox(width: 8),
                const Icon(
                  Icons.drag_indicator,
                  size: 16,
                  color: Color(0xFF94A3B8),
                ),
                const Spacer(),
                SizedBox(
                  width: 26,
                  height: 26,
                  child: IconButton(
                    onPressed: widget.onDelete,
                    padding: EdgeInsets.zero,
                    iconSize: 16,
                    constraints: const BoxConstraints.tightFor(
                      width: 26,
                      height: 26,
                    ),
                    icon: const Icon(
                      Icons.close,
                      color: Color(0xFF64748B),
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
        Expanded(
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12),
            child: Align(
              alignment: Alignment.centerLeft,
              child: TextField(
                controller: _controller,
                onChanged: widget.onLabelChanged,
                maxLines: 1,
                style: const TextStyle(
                  fontSize: 15,
                  fontWeight: FontWeight.w600,
                  color: Color(0xFF0F172A),
                ),
                decoration: const InputDecoration(
                  isDense: true,
                  border: InputBorder.none,
                  hintText: 'Name',
                  hintStyle: TextStyle(color: Color(0xFF94A3B8)),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}
