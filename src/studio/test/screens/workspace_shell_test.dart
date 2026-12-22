import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:qtclass_studio/screens/workspace_shell.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  Widget shell() => MaterialApp(
    home: WorkspaceShell(
      homeScreen: const Center(child: Text('首页页')),
      courseListScreen: const Center(child: Text('课程页')),
      cohortScreen: const Center(child: Text('班级页')),
      walletScreen: const Center(child: Text('账目页')),
    ),
  );

  testWidgets('侧边导航四项：首页 / 课程 / 班级 / 账目，分组为工作台与教学', (tester) async {
    await tester.pumpWidget(shell());
    await tester.pumpAndSettle();

    expect(find.text('工作台'), findsOneWidget);
    expect(find.text('教学'), findsOneWidget);
    for (final label in ['首页', '课程', '班级', '账目']) {
      expect(find.widgetWithText(ListTile, label), findsOneWidget);
    }
    expect(find.widgetWithText(ListTile, '实践'), findsNothing);
    expect(find.text('首页页'), findsOneWidget);
  });

  testWidgets('切换导航展示对应页面', (tester) async {
    await tester.pumpWidget(shell());
    await tester.pumpAndSettle();

    await tester.tap(find.widgetWithText(ListTile, '课程'));
    await tester.pumpAndSettle();
    expect(find.text('课程页'), findsOneWidget);

    await tester.tap(find.widgetWithText(ListTile, '班级'));
    await tester.pumpAndSettle();
    expect(find.text('班级页'), findsOneWidget);

    await tester.tap(find.widgetWithText(ListTile, '账目'));
    await tester.pumpAndSettle();
    expect(find.text('账目页'), findsOneWidget);
  });

  testWidgets('侧栏常驻管理员登录入口', (tester) async {
    await tester.pumpWidget(shell());
    await tester.pumpAndSettle();
    expect(find.text('管理员登录'), findsOneWidget);
  });
}
