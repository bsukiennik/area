# Mobile Technologies Comparative

The purpose of this document is to compare different mobile technologies and select the most appropriate one for the AREA project.

The mobile application is responsible for providing the user interface through which users can interact with the application. It must allow users to manage their accounts, connect external services, create and configure workflows, and monitor their execution. In summary, it needs to mirror the frontend behaviour.

The technologies evaluated are:

- **React Native**
- **Flutter**
- **Kotlin**

## Comparison Criteria

The technologies are evaluated using the following criteria:

| Criteria | Description |
|---|---|
| Performance | Ability to render interfaces efficiently and handle frequent updates. |
| Component architecture | Ability to organise the application into reusable components. |
| Ecosystem | Availability of libraries for navigation, API communication, authentication and UI development. |
| Maintainability | Ease of organising, understanding and extending the codebase. |
| Learning curve | Time and effort required for developers to become productive. |
| Flexibility | Ability to adapt the mobile architecture to the project's requirements. |
| Documentation and community | Availability of documentation, tutorials and community support. |
| Deployment | Ease of building, packaging and distributing the application. |

## Comparative Table

The following table provides a qualitative evaluation of the three technologies.

| Criteria | React Native | Flutter | Kotlin |
|---|---|---|---|
| Performance | Very good | Excellent | Excellent |
| Component architecture | Excellent | Excellent | Very good |
| Ecosystem | Excellent | Very good | Good |
| Maintainability | Very good | Very good | Good |
| Learning curve | Easy for React developers | Moderate | Moderate |
| Flexibility | Excellent | Very good | Good |
| Documentation and community | Excellent | Very good | Very good |
| Deployment | Very good | Very good | Good (Android only) |

These evaluations are qualitative. Actual performance and maintainability depend on the application's architecture, implementation and selected libraries.

## Detailed Comparison for the AREA Project

The AREA mobile client has several specific requirements that influence the technology selection.

### Workflow viewer

One of the main features of the application is a visual workflow viewer.

Users must be able to create workflows by connecting triggers, conditions and reactions. This requires an interactive interface that supports nodes, connections, drag-and-drop interactions and dynamic updates.

React Native provides access to libraries such as `react-native-svg` and `react-native-skia`, which can be used to render node-based editors and interactive diagrams. It can also reuse the React Flow model and utilities already used by the web frontend, either directly or through a thin mobile-specific wrapper.

Flutter provides its own custom painting and gesture APIs (`CustomPainter`, `GestureDetector`) and dedicated graph packages. Kotlin can also build a custom `Canvas` view, as demonstrated in the proof of concept.

Both alternatives are technically capable of implementing the viewer, but they require rewriting the graph logic in a different ecosystem with little reuse from the existing web codebase.

**Preferred technology: React Native.**

### API communication

The mobile application must communicate with the Go backend through HTTP requests.

It must retrieve user information, manage authentication, obtain available services and actions, create workflows and display their execution status.

All three technologies support HTTP communication.

React Native can use the native Fetch API or Axios for requests. TanStack Query can additionally manage server-side data, caching, loading states and automatic updates. Since the web frontend already uses this stack, request logic, types and validation schemas can be shared between both clients.

Flutter relies on packages such as `http` or `dio`, while Kotlin typically uses Retrofit and OkHttp. Both are mature solutions, but they introduce a separate set of conventions and models that cannot be reused from the React frontend.

**Preferred technology: React Native.**

### Dynamic interface

The application must update its interface when users interact with workflows or when new information becomes available.

For example, selecting a trigger should update the available configuration options. Adding a condition may change which fields are displayed. Workflow execution information may also need to be refreshed.

React Native's component-based architecture and state management ecosystem are well suited to this type of interface. It shares the same mental model and, in many cases, the same state management libraries as the web frontend.

Flutter provides a reactive widget system that handles these requirements effectively, and Kotlin offers Jetpack Compose or the traditional view system. Both, however, require the team to maintain a second UI architecture.

**Preferred technology: React Native.**

### Maintainability and extensibility

The application will likely gain additional integrations and features throughout development.

The mobile client should therefore be organised into reusable components and independent modules.

React Native allows the team to organise the application by responsibility, such as authentication, workflow management, service integrations and user settings. It also allows shared logic, types and constants to be extracted into a common package used by both the web and mobile applications.

Flutter and Kotlin provide good structuring options, but they require maintaining separate implementations for features that already exist in the React frontend.

**Preferred technology: React Native.**

### Deployment

The mobile application must be independently buildable and distributable to Android and iOS devices.

React Native with Expo supports managed builds through EAS, over-the-air updates and a web target, while still allowing a native build when required.

Flutter produces platform-specific builds and offers good tooling, but it remains a separate toolchain. Kotlin, as evaluated in the proof of concept, only targets Android, which does not satisfy the requirement of reaching iOS users with the same codebase.

**Preferred technology: React Native.**

### Code sharing with the web frontend

The AREA frontend is implemented in React. Choosing React Native allows the team to reuse:

- components and design system conventions;
- API clients, request types and validation logic;
- state management patterns and libraries;
- the workflow graph model and its utilities.

This reduces duplication, keeps both clients consistent and lowers the long-term maintenance cost. Flutter and Kotlin do not offer this level of reuse because they are based on different languages and ecosystems.

**Preferred technology: React Native.**

## Decision

After comparing the different technologies, **React Native is selected for the AREA mobile application**.

The main reasons for this decision are:

1. **Code sharing:** React Native allows the mobile client to share logic, types and conventions with the existing React web frontend, reducing duplication and keeping both interfaces consistent.
2. **Workflow viewer:** React Native provides `react-native-svg` and `react-native-skia`, and can reuse the graph model and utilities already built for the web editor.
3. **Component architecture:** React makes it possible to create reusable components and organise the screens into independent modules.
4. **Ecosystem:** React Native has a large ecosystem of libraries for navigation, API communication, state management, authentication and testing.
5. **Flexibility:** React Native allows the team to choose the architecture and tools that best fit the project, while supporting Android, iOS and web from a single codebase.
6. **Learning curve:** Since the team already develops the web frontend in React, the transition to React Native is faster than adopting Dart or Kotlin.
7. **Deployment:** Expo and EAS simplify building and distributing the application, while still allowing native builds when necessary.
8. **Maintainability:** Sharing code and conventions between the web and mobile clients reduces long-term maintenance effort as new integrations and features are added.

Although Flutter offers excellent rendering performance and Kotlin provides the most direct access to Android capabilities, neither can match the reuse and consistency that React Native brings to a project whose web frontend is already built with React.

See the [POC report](poc-report.md) for more details.
