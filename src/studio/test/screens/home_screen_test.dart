import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:qtclass_studio/models/cohort_state.dart';
import 'package:qtclass_studio/models/enrollment.dart';
import 'package:qtclass_studio/screens/home_screen.dart';
import 'package:qtclass_studio/services/cohort_api.dart';
import 'package:qtclass_studio/services/enrollment_api.dart';

import '../course_fixture.dart';
import '../helpers/provider_fakes.dart';

Future<void> _noop() async {}

const _cohorts = [
  CohortState(
    id: 'ai-programming-1',
    course: 'vibe-coding',
    name: '首期',
    phase: CohortPhase.recruiting,
  ),
  CohortState(
    id: 'ai-office-1',
    course: 'knowledge-work',
    name: '首期',
    phase: CohortPhase.running,
  ),
  CohortState(
    id: 'ai-creative-2',
    course: 'knowledge-work',
    name: '二期',
    phase: CohortPhase.closed,
  ),
];

final _board = EnrollmentBoard(
  rows: [
    Enrollment(
      subject: 'sub-1',
      username: 'alice',
      cohortId: 'ai-programming-1',
      createdAt: DateTime(2026, 12, 8, 10, 30),
    ),
    Enrollment(
      subject: 'sub-2',
      username: 'bob',
      cohortId: 'ai-programming-1',
      createdAt: DateTime(2026, 12, 8, 11, 5),
    ),
  ],
  counts: {'ai-programming-1': 2},
);

Widget _app({
  CohortApi? cohortApi,
  EnrollmentApi? enrollmentApi,
  VoidCallback? onOpenCourses,
  VoidCallback? onOpenCohorts,
  void Function(String cohortId)? onOpenCohort,
}) => MaterialApp(
  home: HomeScreen(
    cohortApi: cohortApi ?? FakeCohortApi(cohorts: _cohorts),
    enrollmentApi: enrollmentApi ?? FakeEnrollmentApi(board: _board),
    courseLoader: _noop,
    onOpenCourses: onOpenCourses,
    onOpenCohorts: onOpenCohorts,
    onOpenCohort: onOpenCohort,
  ),
);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    await loadCourseFixture();
  });

  testWidgets('工作概览展示课程与班级数量与实际数据', (tester) async {
    await tester.pumpWidget(_app());
    await tester.pumpAndSettle();

    expect(find.text('首页'), findsOneWidget);
    expect(find.text('工作概览与待处理事项'), findsOneWidget);
    expect(find.text('课程'), findsOneWidget);
    expect(find.text('班级'), findsOneWidget);
    expect(find.text('实践'), findsNothing);
    expect(find.text('5'), findsOneWidget);
    expect(find.text('3'), findsOneWidget);
    expect(find.text('查看课程 ->'), findsOneWidget);
    expect(find.text('查看班级 ->'), findsOneWidget);
    expect(find.text('查看项目 ->'), findsNothing);
  });

  testWidgets('待处理来自报名聚合与状态机下一步', (tester) async {
    await tester.pumpWidget(_app());
    await tester.pumpAndSettle();

    expect(find.text('待处理'), findsOneWidget);
    expect(find.text('AI编程 · 首期'), findsOneWidget);
    expect(find.text('报名 2 人 · 下一步：进行中'), findsOneWidget);
    expect(find.text('知识工作 · 首期'), findsOneWidget);
    expect(find.text('下一步：已结课'), findsOneWidget);
    // 已结课班级不再待处理
    expect(find.text('知识工作 · 二期'), findsNothing);
  });

  testWidgets('对象概览触发对应跳转回调', (tester) async {
    final opened = <String>[];
    await tester.pumpWidget(
      _app(
        onOpenCourses: () => opened.add('courses'),
        onOpenCohorts: () => opened.add('cohorts'),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('查看课程 ->'));
    await tester.tap(find.text('查看班级 ->'));
    await tester.pumpAndSettle();

    expect(opened, ['courses', 'cohorts']);
  });

  testWidgets('待处理事项进入对应班级详情', (tester) async {
    final opened = <String>[];
    await tester.pumpWidget(_app(onOpenCohort: opened.add));
    await tester.pumpAndSettle();

    await tester.tap(find.text('AI编程 · 首期'));
    await tester.pumpAndSettle();
    expect(opened, ['ai-programming-1']);
  });

  testWidgets('没有待处理事项时诚实提示', (tester) async {
    await tester.pumpWidget(
      _app(
        cohortApi: FakeCohortApi(
          cohorts: const [
            CohortState(
              id: 'ai-creative-2',
              course: 'knowledge-work',
              name: '二期',
              phase: CohortPhase.closed,
            ),
          ],
        ),
        enrollmentApi: FakeEnrollmentApi(board: EnrollmentBoard.empty),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('没有待处理事项'), findsOneWidget);
  });

  testWidgets('未登录拿不到报名数时不阻塞待处理', (tester) async {
    await tester.pumpWidget(
      _app(
        enrollmentApi: FakeEnrollmentApi(
          error: const EnrollmentApiException('未登录：报名数据需要管理员账号', 401),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('AI编程 · 首期'), findsOneWidget);
    expect(find.text('下一步：进行中'), findsOneWidget);
    expect(find.textContaining('报名'), findsNothing);
  });

  testWidgets('班级加载失败给错误与重试', (tester) async {
    await tester.pumpWidget(
      _app(
        cohortApi: FakeCohortApi(
          fetchError: const CohortApiException('班级加载失败（HTTP 503）', 503),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.textContaining('HTTP 503'), findsOneWidget);
    expect(find.text('重新加载'), findsOneWidget);
    // 班级统计不可用时课程概览仍展示
    expect(find.text('5'), findsOneWidget);
    expect(find.text('—'), findsOneWidget);
  });
}
