package com.example.poc_kotlin

import android.content.res.ColorStateList
import android.graphics.Color
import android.os.Bundle
import android.view.ViewGroup
import android.widget.EditText
import android.widget.FrameLayout
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity
import com.example.poc_kotlin.databinding.ActivityGraphBuilderBinding

class GraphBuilderActivity : AppCompatActivity() {

    private lateinit var binding: ActivityGraphBuilderBinding

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        binding = ActivityGraphBuilderBinding.inflate(layoutInflater)
        setContentView(binding.root)

        binding.graphCanvas.onStateChanged = { updateHeader() }
        binding.graphCanvas.onRenameRequested = { id, label -> showRenameDialog(id, label) }

        binding.addNodeButton.setOnClickListener { binding.graphCanvas.addNode() }
        binding.linkNodesButton.setOnClickListener { binding.graphCanvas.toggleLinkMode() }

        updateHeader()
    }

    private fun updateHeader() {
        val canvas = binding.graphCanvas
        binding.hintText.text = when {
            !canvas.linkMode ->
                "Drag a node to move · tap a node to rename · tap a line to delete it."

            canvas.hasLinkSource -> "Now tap a second node to connect them."
            else -> "Tap a node to start a connection."
        }
        binding.linkNodesButton.text = if (canvas.linkMode) "Cancel link" else "Link nodes"

        val active = canvas.linkMode
        binding.linkNodesButton.backgroundTintList = ColorStateList.valueOf(
            if (active) Color.parseColor("#2563EB") else Color.WHITE,
        )
        binding.linkNodesButton.setTextColor(
            if (active) Color.WHITE else Color.parseColor("#0F172A"),
        )
        binding.linkNodesButton.strokeColor = ColorStateList.valueOf(
            if (active) Color.parseColor("#2563EB") else Color.parseColor("#CBD5E1"),
        )
    }

    private fun showRenameDialog(id: String, currentLabel: String) {
        val density = resources.displayMetrics.density
        val input = EditText(this).apply {
            setText(currentLabel)
            setSelection(currentLabel.length)
            setSingleLine()
        }
        val container = FrameLayout(this).apply {
            val horizontal = (20 * density).toInt()
            val top = (12 * density).toInt()
            setPadding(horizontal, top, horizontal, 0)
            addView(
                input,
                FrameLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ),
            )
        }

        AlertDialog.Builder(this)
            .setTitle("Rename node")
            .setView(container)
            .setPositiveButton("Save") { _, _ ->
                binding.graphCanvas.renameNode(id, input.text.toString())
            }
            .setNegativeButton("Cancel", null)
            .show()
    }
}
