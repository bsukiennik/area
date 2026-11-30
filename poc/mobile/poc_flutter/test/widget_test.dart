import 'package:flutter_test/flutter_test.dart';

import 'package:poc_flutter/main.dart';

void main() {
  testWidgets('Graph builder starts with a node and can add more', (
    WidgetTester tester,
  ) async {
    await tester.pumpWidget(const MyApp());

    expect(find.text('Graph Builder (Flutter)'), findsOneWidget);
    expect(find.text('Node 1'), findsOneWidget);

    await tester.tap(find.text('+ Add node'));
    await tester.pumpAndSettle();

    expect(find.text('Node 2'), findsOneWidget);
  });
}
