# AREA mobile client POC

This folder is dedicated to the POC of the AREA project mobile client.

It tests multiple backends, including:
- React native + Expo
- Flutter
- Kotlin

## How to test

In order to test the mobile client, you'll need a android sdk and emulator (preferably android studio).

Each project is a very different stack so it needs specials way to launch itself:

# React Native:

You'll need to set up env var to your android studio file location:

```Bash
export ANDROID_HOME=$HOME/Android/Sdk
export PATH=$PATH:$ANDROID_HOME/emulator
export PATH=$PATH:$ANDROID_HOME/platform-tools
```

then you will need to init the project and launch it

```Bash
npm install
npm run android
```

# Flutter

in order to launch flutter with android, you have 2 way:

- either launch the emulator and then lanching the app (emulator specific configuration)
- do woth in one with flutter cli

flutter cli:
```Bash
flutter emulator --launch [device_name]
```

emulator then flutter:
```Bash
emulator -avd [device_name]
flutter run
```

# Kotlin

Since android studio is built especially for this we'll use the built-in functionnality.

Register the kotlin directory as a project and execute the project, everything should be launching correctly.

## Criterias

- How easy it is to learn and write the language with the documentation
- How can the technology manage letting the user build his own workflow (nodes, edges, interactions)
- How the technology handles the interface updates and gestures
- How code and conventions can be shared with the React web frontend
- How the technology integrates other libraries
- How hard it is to build and deploy the app on Android and iOS

## The decision

### React Native

React Native is easy to pick up for a team that already knows React. Components, hooks and styles work with the same mental model as the web frontend, and the documentation is complete.

Building the workflow graph is straightforward: nodes are simple components positioned with `position: "absolute"` and moved with `PanResponder`, while edges are rendered with rotated `View`s. The drag, rename, link and delete interactions all work without extra libraries.

Updates are handled by React state, so the interface re-renders consistently when a node is added, moved or linked. Since it shares the same state management and types as the web client, the workflow model can be reused between both.

Adding the Expo toolchain was easy and it supports Android, iOS and web from a single codebase.

### Flutter

Flutter is moderately easy to learn, but it requires learning Dart and its widget system. The documentation is good but the help for graph editors is limited.

The workflow graph is built with a `Stack`, `CustomPainter` for the edges and `GestureDetector` for the interactions. It works well, but the graph logic and hit detection have to be written from scratch.

The reactive widget system handles interface updates well, and gestures are powerful, but the team has to maintain a second UI architecture and ecosystem.

Adding Flutter was fine, but it is a separate toolchain and produces builds independently from the web frontend.

### Kotlin

Kotlin is moderately easy to learn, especially for developers used to Android. The documentation is widely available, but this POC had to build the graph with a custom `Canvas` `View`, which required a lot of manual drawing and touch handling.

The workflow graph works through a custom `GraphCanvasView` that draws nodes and edges and handles the drag and link gestures by hand. It gives the most direct access to Android, but the code is verbose and hard to reuse.

Adding Kotlin was ok, but this POC only targets Android, so it cannot reach iOS users with the same codebase.

---

**Based on these criterias, we decided to use React Native for the AREA mobile client.**
