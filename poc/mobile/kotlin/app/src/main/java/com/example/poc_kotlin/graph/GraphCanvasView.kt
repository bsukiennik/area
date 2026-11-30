package com.example.poc_kotlin.graph

import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RectF
import android.graphics.Typeface
import android.text.TextPaint
import android.text.TextUtils
import android.util.AttributeSet
import android.view.MotionEvent
import android.view.View
import kotlin.math.abs
import kotlin.math.hypot

class GraphCanvasView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0,
) : View(context, attrs, defStyleAttr) {

    private class Node(val id: String, var label: String, var x: Float, var y: Float)

    private class Edge(val id: String, val source: String, val target: String)

    private val nodes = mutableListOf<Node>()
    private val edges = mutableListOf<Edge>()
    private var nextId = 1

    var linkMode: Boolean = false
        private set

    val hasLinkSource: Boolean
        get() = linkSourceId != null

    private var linkSourceId: String? = null

    var onStateChanged: (() -> Unit)? = null
    var onRenameRequested: ((id: String, label: String) -> Unit)? = null

    private val density = resources.displayMetrics.density
    private fun dp(value: Float) = value * density

    private val nodeWidth = dp(150f)
    private val nodeHeight = dp(64f)
    private val headerHeight = dp(28f)
    private val cornerRadius = dp(12f)
    private val deleteSize = dp(28f)
    private val touchSlop = dp(6f)

    private val cardPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.WHITE
    }
    private val headerPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.parseColor("#F1F5F9")
    }
    private val borderPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = dp(1f)
        color = Color.parseColor("#CBD5E1")
    }
    private val activeBorderPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = dp(2f)
        color = Color.parseColor("#2563EB")
    }
    private val edgePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = dp(3f)
        strokeCap = Paint.Cap.ROUND
        color = Color.parseColor("#94A3B8")
    }
    private val activeEdgePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = dp(3f)
        strokeCap = Paint.Cap.ROUND
        color = Color.parseColor("#2563EB")
    }
    private val labelPaint = TextPaint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.parseColor("#0F172A")
        textSize = dp(15f)
        typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
    }
    private val headerTextPaint = TextPaint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.parseColor("#2563EB")
        textSize = dp(12f)
        typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
    }
    private val gripPaint = TextPaint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.parseColor("#94A3B8")
        textSize = dp(16f)
        textAlign = Paint.Align.CENTER
    }
    private val deletePaint = TextPaint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.parseColor("#64748B")
        textSize = dp(18f)
        textAlign = Paint.Align.CENTER
    }

    private val headerPath = Path()
    private val cardRect = RectF()

    private var draggingNode: Node? = null
    private var dragOffsetX = 0f
    private var dragOffsetY = 0f
    private var downX = 0f
    private var downY = 0f
    private var moved = false
    private var downNode: Node? = null
    private var downOnDelete = false

    init {
        addNode()
    }

    fun addNode() {
        val count = nodes.size
        val x = dp(24f) + (count % 2) * dp(180f)
        val y = dp(24f) + (count / 2) * dp(96f)
        nodes.add(Node(id = "node-${nextId++}", label = "Node ${count + 1}", x = x, y = y))
        invalidate()
        notifyState()
    }

    fun toggleLinkMode(): Boolean {
        linkMode = !linkMode
        linkSourceId = null
        invalidate()
        notifyState()
        return linkMode
    }

    fun renameNode(id: String, label: String) {
        val node = nodes.firstOrNull { it.id == id } ?: return
        node.label = label
        invalidate()
        notifyState()
    }

    private fun notifyState() {
        onStateChanged?.invoke()
    }

    private fun Node.centerX() = x + nodeWidth / 2f

    private fun Node.centerY() = y + nodeHeight / 2f

    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)

        val byId = nodes.associateBy { it.id }
        for (edge in edges) {
            val source = byId[edge.source] ?: continue
            val target = byId[edge.target] ?: continue
            val paint = if (edge.source == linkSourceId || edge.target == linkSourceId) {
                activeEdgePaint
            } else {
                edgePaint
            }
            canvas.drawLine(source.centerX(), source.centerY(), target.centerX(), target.centerY(), paint)
        }

        for (node in nodes) {
            drawNode(canvas, node, node.id == linkSourceId)
        }
    }

    private fun drawNode(canvas: Canvas, node: Node, active: Boolean) {
        cardRect.set(node.x, node.y, node.x + nodeWidth, node.y + nodeHeight)
        canvas.drawRoundRect(cardRect, cornerRadius, cornerRadius, cardPaint)

        headerPath.reset()
        val r = cornerRadius
        headerPath.addRoundRect(
            RectF(node.x, node.y, node.x + nodeWidth, node.y + headerHeight),
            floatArrayOf(r, r, r, r, 0f, 0f, 0f, 0f),
            Path.Direction.CW,
        )
        canvas.drawPath(headerPath, headerPaint)

        canvas.drawRoundRect(
            cardRect,
            cornerRadius,
            cornerRadius,
            if (active) activeBorderPaint else borderPaint,
        )

        val headerBaseline = node.y + headerHeight / 2f -
            (headerTextPaint.descent() + headerTextPaint.ascent()) / 2f
        if (linkMode) {
            val text = if (active) "Select a target…" else "Tap to link"
            canvas.drawText(text, node.x + dp(10f), headerBaseline, headerTextPaint)
        } else {
            canvas.drawText("≡", node.x + dp(16f), headerBaseline, gripPaint)
            val deleteBaseline = node.y + headerHeight / 2f -
                (deletePaint.descent() + deletePaint.ascent()) / 2f
            canvas.drawText(
                "×",
                node.x + nodeWidth - deleteSize / 2f - dp(4f),
                deleteBaseline,
                deletePaint,
            )
        }

        val display = TextUtils.ellipsize(
            node.label,
            labelPaint,
            nodeWidth - dp(24f),
            TextUtils.TruncateAt.END,
        ).toString()
        val bodyCenterY = node.y + headerHeight + (nodeHeight - headerHeight) / 2f
        val labelBaseline = bodyCenterY - (labelPaint.descent() + labelPaint.ascent()) / 2f
        canvas.drawText(display, node.x + dp(12f), labelBaseline, labelPaint)
    }

    private fun nodeAt(x: Float, y: Float): Node? = nodes.lastOrNull {
        x >= it.x && x <= it.x + nodeWidth && y >= it.y && y <= it.y + nodeHeight
    }

    private fun isOnDelete(node: Node, x: Float, y: Float): Boolean {
        val left = node.x + nodeWidth - deleteSize - dp(4f)
        return x >= left && x <= node.x + nodeWidth && y >= node.y && y <= node.y + headerHeight
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        val x = event.x
        val y = event.y

        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                downX = x
                downY = y
                moved = false
                val node = nodeAt(x, y)
                downNode = node
                if (linkMode) {
                    return true
                }
                downOnDelete = node != null && isOnDelete(node, x, y)
                if (node != null && !downOnDelete) {
                    draggingNode = node
                    dragOffsetX = x - node.x
                    dragOffsetY = y - node.y
                }
                return true
            }

            MotionEvent.ACTION_MOVE -> {
                if (!moved && (abs(x - downX) > touchSlop || abs(y - downY) > touchSlop)) {
                    moved = true
                }
                if (moved) {
                    draggingNode?.let { node ->
                        node.x = x - dragOffsetX
                        node.y = y - dragOffsetY
                        invalidate()
                    }
                }
                return true
            }

            MotionEvent.ACTION_UP -> {
                if (linkMode) {
                    nodeAt(x, y)?.let { pickNode(it.id) }
                } else if (!moved) {
                    when {
                        downOnDelete -> downNode?.let { removeNode(it.id) }
                        draggingNode != null -> {
                            val node = draggingNode!!
                            onRenameRequested?.invoke(node.id, node.label)
                        }

                        downNode == null -> removeEdgeNear(x, y)
                    }
                }
                draggingNode = null
                downNode = null
                downOnDelete = false
                return true
            }

            MotionEvent.ACTION_CANCEL -> {
                draggingNode = null
                downNode = null
                downOnDelete = false
                return true
            }
        }
        return super.onTouchEvent(event)
    }

    private fun pickNode(id: String) {
        val source = linkSourceId
        if (source == null) {
            linkSourceId = id
            invalidate()
            notifyState()
            return
        }
        if (source == id) {
            linkSourceId = null
            invalidate()
            notifyState()
            return
        }

        val exists = edges.any {
            (it.source == source && it.target == id) ||
                (it.source == id && it.target == source)
        }
        if (!exists) {
            edges.add(Edge(id = "edge-${nextId++}", source = source, target = id))
        }
        linkSourceId = null
        linkMode = false
        invalidate()
        notifyState()
    }

    private fun removeNode(id: String) {
        nodes.removeAll { it.id == id }
        edges.removeAll { it.source == id || it.target == id }
        if (linkSourceId == id) linkSourceId = null
        invalidate()
        notifyState()
    }

    private fun removeEdgeNear(x: Float, y: Float) {
        val byId = nodes.associateBy { it.id }
        var closest: Edge? = null
        var best = dp(16f)
        for (edge in edges) {
            val source = byId[edge.source] ?: continue
            val target = byId[edge.target] ?: continue
            val distance = distanceToSegment(
                x,
                y,
                source.centerX(),
                source.centerY(),
                target.centerX(),
                target.centerY(),
            )
            if (distance < best) {
                best = distance
                closest = edge
            }
        }
        closest?.let {
            edges.remove(it)
            invalidate()
            notifyState()
        }
    }

    private fun distanceToSegment(
        px: Float,
        py: Float,
        ax: Float,
        ay: Float,
        bx: Float,
        by: Float,
    ): Float {
        val abx = bx - ax
        val aby = by - ay
        val lengthSquared = abx * abx + aby * aby
        if (lengthSquared == 0f) return hypot(px - ax, py - ay)
        val t = (((px - ax) * abx + (py - ay) * aby) / lengthSquared).coerceIn(0f, 1f)
        return hypot(px - (ax + abx * t), py - (ay + aby * t))
    }
}
