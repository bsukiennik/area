import { useCallback, useState } from "react";
import { Pressable, SafeAreaView, StyleSheet, Text, View } from "react-native";
import FlowEdges from "./components/FlowEdges";
import FlowNode from "./components/FlowNode";
import { hasEdge, makeId } from "./constants/flow";

const START_NODE = {
  id: "node-start",
  label: "Node 1",
  position: { x: 28, y: 110 },
};

export default function App() {
  const [nodes, setNodes] = useState([START_NODE]);
  const [edges, setEdges] = useState([]);
  const [linkMode, setLinkMode] = useState(false);
  const [linkSource, setLinkSource] = useState(null);

  const addNode = useCallback(() => {
    setNodes((prev) => {
      const count = prev.length;
      return [
        ...prev,
        {
          id: makeId("node"),
          label: `Node ${count + 1}`,
          position: {
            x: 28 + (count % 2) * 180,
            y: 110 + Math.floor(count / 2) * 96,
          },
        },
      ];
    });
  }, []);

  const moveNode = useCallback((id, x, y) => {
    setNodes((prev) =>
      prev.map((node) => (node.id === id ? { ...node, position: { x, y } } : node)),
    );
  }, []);

  const renameNode = useCallback((id, label) => {
    setNodes((prev) =>
      prev.map((node) => (node.id === id ? { ...node, label } : node)),
    );
  }, []);

  const deleteNode = useCallback((id) => {
    setNodes((prev) => prev.filter((node) => node.id !== id));
    setEdges((prev) => prev.filter((edge) => edge.source !== id && edge.target !== id));
    setLinkSource((prev) => (prev === id ? null : prev));
  }, []);

  const deleteEdge = useCallback((id) => {
    setEdges((prev) => prev.filter((edge) => edge.id !== id));
  }, []);

  const pickNode = useCallback(
    (id) => {
      if (!linkSource) {
        setLinkSource(id);
        return;
      }
      if (linkSource === id) {
        setLinkSource(null);
        return;
      }
      setEdges((prev) =>
        hasEdge(prev, linkSource, id)
          ? prev
          : [...prev, { id: makeId("edge"), source: linkSource, target: id }],
      );
      setLinkSource(null);
      setLinkMode(false);
    },
    [linkSource],
  );

  const toggleLinkMode = useCallback(() => {
    setLinkMode((prev) => !prev);
    setLinkSource(null);
  }, []);

  return (
    <SafeAreaView style={styles.safe}>
      <View style={styles.header}>
        <Text style={styles.title}>Graph Builder (React Native)</Text>
        <Text style={styles.subtitle}>
          {linkMode
            ? linkSource
              ? "Now tap a second node to connect them."
              : "Tap a node to start a connection."
            : "Drag the grey bar to move · edit the name · tap a line to delete it."}
        </Text>
      </View>

      <View style={styles.canvas}>
        <FlowEdges
          nodes={nodes}
          edges={edges}
          linkSource={linkSource}
          onDeleteEdge={deleteEdge}
        />
        {nodes.map((node) => (
          <FlowNode
            key={node.id}
            node={node}
            linkMode={linkMode}
            isSource={linkSource === node.id}
            onMove={moveNode}
            onChangeLabel={renameNode}
            onDelete={deleteNode}
            onPick={pickNode}
          />
        ))}
        {nodes.length === 0 && (
          <View style={styles.empty} pointerEvents="none">
            <Text style={styles.emptyText}>No nodes yet. Tap “Add node”.</Text>
          </View>
        )}
      </View>

      <View style={styles.toolbar}>
        <Pressable style={styles.button} onPress={addNode}>
          <Text style={styles.buttonText}>+ Add node</Text>
        </Pressable>
        <Pressable
          style={[styles.button, styles.linkButton, linkMode && styles.buttonActive]}
          onPress={toggleLinkMode}
        >
          <Text
            style={[
              styles.buttonText,
              styles.linkButtonText,
              linkMode && styles.buttonTextActive,
            ]}
          >
            {linkMode ? "Cancel link" : "Link nodes"}
          </Text>
        </Pressable>
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: "#e2e8f0",
  },
  header: {
    paddingHorizontal: 20,
    paddingTop: 16,
    paddingBottom: 8,
  },
  title: {
    fontSize: 22,
    fontWeight: "800",
    color: "#0f172a",
  },
  subtitle: {
    marginTop: 4,
    fontSize: 12,
    color: "#475569",
  },
  canvas: {
    flex: 1,
    marginHorizontal: 12,
    borderRadius: 16,
    backgroundColor: "#f8fafc",
    borderWidth: 1,
    borderColor: "#e2e8f0",
    overflow: "hidden",
  },
  empty: {
    ...StyleSheet.absoluteFillObject,
    alignItems: "center",
    justifyContent: "center",
  },
  emptyText: {
    color: "#94a3b8",
    fontSize: 14,
  },
  toolbar: {
    flexDirection: "row",
    gap: 12,
    padding: 16,
  },
  button: {
    flex: 1,
    height: 48,
    borderRadius: 12,
    alignItems: "center",
    justifyContent: "center",
    backgroundColor: "#0f172a",
  },
  linkButton: {
    backgroundColor: "#ffffff",
    borderWidth: 1,
    borderColor: "#cbd5e1",
  },
  buttonActive: {
    backgroundColor: "#2563eb",
    borderColor: "#2563eb",
  },
  buttonText: {
    fontSize: 15,
    fontWeight: "700",
    color: "#ffffff",
  },
  linkButtonText: {
    color: "#0f172a",
  },
  buttonTextActive: {
    color: "#ffffff",
  },
});
