import 'package:flutter/material.dart';

import '../theme/studio_theme.dart';
import '../widgets/common/account_entry.dart';
import 'cohort_detail_screen.dart';
import 'cohort_screen.dart';
import 'course_list_screen.dart';
import 'home_screen.dart';
import 'wallet_admin_screen.dart';

/// 工作台外壳 — 固定侧边栏 + 弹性内容区。
///
/// 侧栏分组：工作台（首页）、教学（课程 / 班级）；底部是运营（账目）与管理员身份入口。
/// 详情页经各标签页内部导航进入，一级导航保持不变并始终选中所属栏目；
/// 课时预览经根导航打开，不显示侧栏。
/// 实践页已下线（provider 不再下发众包任务），侧栏不再有实践组。
class WorkspaceShell extends StatefulWidget {
  const WorkspaceShell({
    super.key,
    this.homeScreen,
    this.courseListScreen,
    this.cohortScreen,
    this.walletScreen,
  });

  /// 测试注入用；缺省走真实页面。
  final Widget? homeScreen;
  final Widget? courseListScreen;
  final Widget? cohortScreen;
  final Widget? walletScreen;

  @override
  State<WorkspaceShell> createState() => _WorkspaceShellState();
}

class _WorkspaceShellState extends State<WorkspaceShell> {
  int _index = 0;
  final GlobalKey<NavigatorState> _cohortNavKey = GlobalKey<NavigatorState>();

  static const _labels = ['首页', '课程', '班级', '账目'];
  static const _icons = [
    Icons.home_outlined,
    Icons.menu_book_outlined,
    Icons.groups_outlined,
    Icons.account_balance_wallet_outlined,
  ];

  void _go(int index) => setState(() => _index = index);

  void _openCohort(String cohortId) {
    _go(2);
    if (widget.cohortScreen != null) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _cohortNavKey.currentState?.push(
        MaterialPageRoute(
          builder: (_) => CohortDetailScreen(cohortId: cohortId),
        ),
      );
    });
  }

  Widget _nested(Widget home, {Key? key}) => Navigator(
    key: key,
    onGenerateRoute: (settings) =>
        MaterialPageRoute(builder: (_) => home, settings: settings),
  );

  @override
  Widget build(BuildContext context) {
    final home =
        widget.homeScreen ??
        HomeScreen(
          onOpenCourses: () => _go(1),
          onOpenCohorts: () => _go(2),
          onOpenCohort: _openCohort,
        );
    final courses =
        widget.courseListScreen ?? _nested(const CourseListScreen());
    final cohorts =
        widget.cohortScreen ??
        _nested(const CohortScreen(), key: _cohortNavKey);
    final wallet = widget.walletScreen ?? _nested(const WalletAdminScreen());
    final pages = [home, courses, cohorts, wallet];

    return Scaffold(
      body: LayoutBuilder(
        builder: (context, constraints) {
          final compact = constraints.maxWidth < 720;
          return Row(
            children: [
              _Sidebar(
                compact: compact,
                selectedIndex: _index,
                labels: _labels,
                icons: _icons,
                onSelect: _go,
              ),
              Expanded(
                child: IndexedStack(index: _index, children: pages),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _Sidebar extends StatelessWidget {
  const _Sidebar({
    required this.compact,
    required this.selectedIndex,
    required this.labels,
    required this.icons,
    required this.onSelect,
  });

  final bool compact;
  final int selectedIndex;
  final List<String> labels;
  final List<IconData> icons;
  final ValueChanged<int> onSelect;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Container(
      width: compact ? 76 : 220,
      decoration: const BoxDecoration(
        color: StudioColors.background,
        border: Border(right: BorderSide(color: StudioColors.divider)),
      ),
      child: SafeArea(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: EdgeInsets.fromLTRB(compact ? 8 : 16, 18, 8, 12),
              child: Text(
                compact ? 'Studio' : '量潮课堂 Studio',
                textAlign: compact ? TextAlign.center : TextAlign.left,
                style: theme.textTheme.titleSmall?.copyWith(
                  fontWeight: FontWeight.w700,
                  color: StudioColors.text,
                ),
              ),
            ),
            Expanded(
              child: ListView(
                padding: EdgeInsets.symmetric(horizontal: compact ? 4 : 8),
                children: [
                  if (!compact) const _GroupLabel('工作台'),
                  _navItem(context, 0),
                  const SizedBox(height: 8),
                  if (!compact) const _GroupLabel('教学'),
                  _navItem(context, 1),
                  _navItem(context, 2),
                  const SizedBox(height: 8),
                  if (!compact) const _GroupLabel('运营'),
                  _navItem(context, 3),
                ],
              ),
            ),
            const Divider(height: 1),
            Padding(
              padding: EdgeInsets.symmetric(
                horizontal: compact ? 4 : 8,
                vertical: 8,
              ),
              child: Align(
                alignment: compact ? Alignment.center : Alignment.centerLeft,
                child: AccountEntry(compact: compact),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _navItem(BuildContext context, int index) {
    final selected = selectedIndex == index;
    if (compact) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 2),
        child: InkWell(
          onTap: () => onSelect(index),
          borderRadius: BorderRadius.circular(8),
          child: Container(
            padding: const EdgeInsets.symmetric(vertical: 8),
            decoration: BoxDecoration(
              color: selected
                  ? StudioColors.brand.withValues(alpha: 0.10)
                  : Colors.transparent,
              borderRadius: BorderRadius.circular(8),
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(
                  icons[index],
                  size: 20,
                  color: selected ? StudioColors.brand : StudioColors.muted,
                ),
                const SizedBox(height: 4),
                Text(
                  labels[index],
                  style: TextStyle(
                    fontSize: 11,
                    fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
                    color: selected ? StudioColors.brand : StudioColors.muted,
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 2),
      child: Material(
        type: MaterialType.transparency,
        child: ListTile(
          dense: true,
          selected: selected,
          selectedColor: StudioColors.brand,
          selectedTileColor: StudioColors.brand.withValues(alpha: 0.10),
          textColor: StudioColors.text,
          iconColor: selected ? StudioColors.brand : StudioColors.muted,
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
          contentPadding: const EdgeInsets.symmetric(horizontal: 12),
          leading: Icon(icons[index], size: 20),
          title: Text(
            labels[index],
            style: TextStyle(
              fontSize: 14,
              fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
            ),
          ),
          onTap: () => onSelect(index),
        ),
      ),
    );
  }
}

class _GroupLabel extends StatelessWidget {
  const _GroupLabel(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(12, 8, 12, 4),
      child: Text(
        text,
        style: const TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.w600,
          color: StudioColors.muted,
        ),
      ),
    );
  }
}
