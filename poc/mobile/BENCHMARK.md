# Graph Builder POCs — Comparative Benchmark

Comparison of the same small **Graph Builder** app:

- React Native (Expo)
- Flutter / Dart
- Native Android / Kotlin (Views)

Feature set is identical in all three: add a node, move it, rename it, link two nodes, delete a node, delete an edge.

> **Methodology / caveats:** measured on one development machine with warm
> Gradle/Metro caches. This is a very small app, so build times are
> indicative, not a controlled benchmark. Release APKs are unsigned where
> applicable. Native React Native APK size is not measured because the Expo
> project is managed (no `android/` folder). Dependency disk usage counts
> only React's project-local `node_modules`.

## 1. Code & footprint

| | React Native (Expo) | Flutter | Kotlin (Android Views) |
|---|---|---|---|
| Sources | 4 JS files | 4 Dart files | 2 `.kt` + 2 XML |
| Direct dependencies | 5 (Expo-managed) | 2 | ~8 AndroidX/Material |
| Dependency disk | `node_modules` 346 MB | shared pub cache | shared Gradle cache |
| Platforms | Android, iOS, **Web** | Android, iOS, Web, desktop | **Android only** |
| Release artifact | web JS **335 KB** (native N/A) | **44 MB** universal APK ≈ **15 MB/ABI** | **2.5 MB** APK (debug 6 MB) |
| Build observed | 1.2 s web bundle | 230 s release, 7 s analyze, <1 s test | 74 s release, 7 s debug, 3 s incremental |
| Automated tests | none | 1 widget test | template only |

### Source layout

| Project | Files |
|---|---|
| React | `App.js`, `components/FlowNode.js`, `components/FlowEdges.js`, `constants/flow.js` |
| Flutter | `lib/main.dart`, `lib/models/graph.dart`, `lib/widgets/graph_node_card.dart`, `lib/widgets/graph_edges_painter.dart` |
| Kotlin | `graph/GraphCanvasView.kt`, `GraphBuilderActivity.kt`, `res/layout/activity_graph_builder.xml`, `res/drawable/graph_canvas_bg.xml` |

## 2. UX / feature parity

| Interaction | React Native | Flutter | Kotlin |
|---|---|---|---|
| Add node | toolbar | toolbar | toolbar |
| Drag | header bar | header bar | **anywhere on card** |
| Rename | **inline TextInput** | **inline TextField** | **dialog** |
| Link | toggle + tap 2 nodes | toggle + tap 2 nodes | toggle + tap 2 nodes |
| Delete node | `×` button | `×` button | `×` hit target |
| Delete edge | tap line | tap near line | tap near line |
| Edges | rotated `View`s | `CustomPainter` | `Canvas` |
| Pan / zoom / arrows | no | no | no |

Kotlin trades inline rename for a dialog (avoids input/gesture conflicts) but
gains drag-anywhere — the most natural feel of the three.

## 3. Developer experience scores (subjective /5)

| Critera | React | Flutter | Kotlin |
|---|---|---|---|
| Implementing this UI | 4.5 | 4 | 2.5 |
| Iteration / hot reload | 5 | 5 | 3.5 |
| Cross-platform reach | 5 | 5 | 1 |
| Tooling & testability | 3.5 | **5** | 4 |
| Type safety | 2.5 | 4.5 | **5** |
| Maintainability of this code | 3.5 | **4** | 2.5 |

## Final

- **Android-only, size/perf critical → Kotlin.**
- **One codebase for iOS + Android with best drawing/tooling → Flutter.**
- **Fast iteration + Web + JS ecosystem → React Native / Expo.**

For a full product, Flutter is the best middle ground here; Kotlin wins on
this PoC's sheer efficiency, but React Native win in term of developpement.

However, since the web frontend is currently developped in React.js, it is better to make the mobile app React Native too so that the code could be easily transferable from one end to another, with library shared, or replacement if not.
