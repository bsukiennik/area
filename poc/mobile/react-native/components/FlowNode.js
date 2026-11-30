import { useMemo, useRef } from "react";
import { PanResponder, Pressable, StyleSheet, Text, TextInput, View } from "react-native";
import { NODE_HEIGHT, NODE_WIDTH } from "../constants/flow";

function DragHeader({ node, onMove }) {
  const positionRef = useRef(node.position);
  positionRef.current = node.position;
  const startRef = useRef(null);

  const responder = useMemo(
    () =>
      PanResponder.create({
        onStartShouldSetPanResponder: () => true,
        onMoveShouldSetPanResponder: () => true,
        onPanResponderGrant: (event) => {
          const { pageX, pageY } = event.nativeEvent;
          startRef.current = {
            pageX,
            pageY,
            x: positionRef.current.x,
            y: positionRef.current.y,
          };
        },
        onPanResponderMove: (event) => {
          const start = startRef.current;
          if (!start) return;
          const { pageX, pageY } = event.nativeEvent;
          onMove(node.id, start.x + pageX - start.pageX, start.y + pageY - start.pageY);
        },
        onPanResponderRelease: () => {
          startRef.current = null;
        },
        onPanResponderTerminate: () => {
          startRef.current = null;
        },
      }),
    [node.id, onMove],
  );

  return (
    <View style={styles.gripZone} {...responder.panHandlers}>
      <Text style={styles.gripText}>≡</Text>
    </View>
  );
}

export default function FlowNode({
  node,
  linkMode,
  isSource,
  onMove,
  onChangeLabel,
  onDelete,
  onPick,
}) {
  return (
    <View
      style={[
        styles.node,
        { left: node.position.x, top: node.position.y },
        isSource && styles.nodeSource,
      ]}
    >
      {linkMode ? (
        <Pressable style={styles.fill} onPress={() => onPick(node.id)}>
          <View style={styles.header}>
            <Text style={styles.linkText}>
              {isSource ? "Select a target…" : "Tap to link"}
            </Text>
          </View>
          <View style={styles.body}>
            <Text style={styles.label} numberOfLines={1}>
              {node.label}
            </Text>
          </View>
        </Pressable>
      ) : (
        <>
          <View style={styles.header}>
            <DragHeader node={node} onMove={onMove} />
            <Pressable
              hitSlop={10}
              style={styles.delete}
              onPress={() => onDelete(node.id)}
            >
              <Text style={styles.deleteText}>×</Text>
            </Pressable>
          </View>
          <TextInput
            value={node.label}
            onChangeText={(text) => onChangeLabel(node.id, text)}
            style={styles.input}
            placeholder="Name"
            placeholderTextColor="#94a3b8"
            underlineColorAndroid="transparent"
          />
        </>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  node: {
    position: "absolute",
    width: NODE_WIDTH,
    height: NODE_HEIGHT,
    borderRadius: 12,
    backgroundColor: "#ffffff",
    borderWidth: 1,
    borderColor: "#cbd5e1",
    shadowColor: "#0f172a",
    shadowOpacity: 0.12,
    shadowRadius: 6,
    shadowOffset: { width: 0, height: 2 },
    elevation: 3,
    overflow: "hidden",
  },
  nodeSource: {
    borderColor: "#2563eb",
    borderWidth: 2,
  },
  fill: {
    flex: 1,
  },
  header: {
    height: 28,
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingHorizontal: 8,
    backgroundColor: "#f1f5f9",
  },
  gripZone: {
    flex: 1,
    alignSelf: "stretch",
    justifyContent: "center",
  },
  gripText: {
    fontSize: 16,
    color: "#94a3b8",
  },
  delete: {
    width: 22,
    height: 22,
    alignItems: "center",
    justifyContent: "center",
  },
  deleteText: {
    fontSize: 18,
    lineHeight: 20,
    color: "#64748b",
  },
  body: {
    flex: 1,
    justifyContent: "center",
    paddingHorizontal: 12,
  },
  label: {
    fontSize: 15,
    fontWeight: "600",
    color: "#0f172a",
  },
  linkText: {
    fontSize: 12,
    color: "#2563eb",
    fontWeight: "600",
  },
  input: {
    flex: 1,
    paddingHorizontal: 12,
    paddingVertical: 0,
    fontSize: 15,
    fontWeight: "600",
    color: "#0f172a",
  },
});
