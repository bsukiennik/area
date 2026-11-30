import { Pressable, StyleSheet, View } from "react-native";
import { getEdgeGeometry } from "../constants/flow";

export default function FlowEdges({ nodes, edges, linkSource, onDeleteEdge }) {
  const nodeById = new Map(nodes.map((node) => [node.id, node]));

  return (
    <View style={StyleSheet.absoluteFill} pointerEvents="box-none">
      {edges.map((edge) => {
        const source = nodeById.get(edge.source);
        const target = nodeById.get(edge.target);
        if (!source || !target) return null;

        const geometry = getEdgeGeometry(source, target);
        const active = linkSource === edge.source || linkSource === edge.target;

        return (
          <Pressable
            key={edge.id}
            onPress={() => onDeleteEdge(edge.id)}
            style={[
              styles.hit,
              {
                left: geometry.left,
                top: geometry.top - HIT_HEIGHT / 2,
                width: geometry.width,
                transform: [{ rotate: `${geometry.angle}deg` }],
              },
            ]}
          >
            <View style={[styles.line, active && styles.lineActive]} />
          </Pressable>
        );
      })}
    </View>
  );
}

const HIT_HEIGHT = 24;

const styles = StyleSheet.create({
  hit: {
    position: "absolute",
    height: HIT_HEIGHT,
    justifyContent: "center",
  },
  line: {
    height: 3,
    width: "100%",
    borderRadius: 2,
    backgroundColor: "#94a3b8",
  },
  lineActive: {
    backgroundColor: "#2563eb",
  },
});
