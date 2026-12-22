import 'package:flutter/material.dart';

import '../models/cohort_state.dart';
import '../services/cohort_api.dart';
import '../services/course_service.dart';
import '../services/enrollment_api.dart';
import '../theme/studio_theme.dart';
import '../widgets/common/state_views.dart';
import '../widgets/common/studio_page.dart';

/// 工作台 · 首页 — 工作概览与待处理入口。
///
/// 对象概览的数量取自 `/courses`、`/cohorts` 返回列表长度（原 `/tasks` 口径已随实践面下线）；
/// 待处理由 `/cohorts` 与 `/admin/enrollments` 聚合。两块区域独立处理加载状态。
class HomeScreen extends StatefulWidget {
  const HomeScreen({
    super.key,
    this.cohortApi,
    this.enrollmentApi,
    this.courseLoader,
    this.onOpenCourses,
    this.onOpenCohorts,
    this.onOpenCohort,
  });

  final CohortApi? cohortApi;
  final EnrollmentApi? enrollmentApi;

  /// 课程目录加载函数；测试注入，缺省走 provider `GET /courses`。
  final Future<void> Function()? courseLoader;

  final VoidCallback? onOpenCourses;
  final VoidCallback? onOpenCohorts;
  final void Function(String cohortId)? onOpenCohort;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  late final CohortApi _cohortApi = widget.cohortApi ?? CohortApi();
  late final EnrollmentApi _enrollmentApi =
      widget.enrollmentApi ?? EnrollmentApi();
  late final Future<void> Function() _courseLoader =
      widget.courseLoader ?? CourseService.load;

  List<CohortState> _cohorts = const [];
  Map<String, int> _counts = const {};

  int? _courseCount;
  int? _cohortCount;
  bool _coursesLoading = true;
  bool _cohortsLoading = true;
  bool _coursesFailed = false;
  bool _cohortsFailed = false;

  bool _pendingLoading = true;
  String? _pendingError;

  @override
  void initState() {
    super.initState();
    _loadCourses();
    _loadCohorts();
  }

  Future<void> _loadCourses() async {
    setState(() {
      _coursesLoading = true;
      _coursesFailed = false;
    });
    try {
      await _courseLoader();
      if (!mounted) return;
      setState(() {
        _courseCount = CourseService.all.length;
        _coursesLoading = false;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _coursesFailed = true;
        _coursesLoading = false;
      });
    }
  }

  Future<void> _loadCohorts() async {
    setState(() {
      _cohortsLoading = true;
      _cohortsFailed = false;
      _pendingLoading = true;
      _pendingError = null;
    });
    try {
      final cohorts = await _cohortApi.fetch();
      if (!mounted) return;
      setState(() {
        _cohorts = cohorts;
        _cohortCount = cohorts.length;
        _cohortsLoading = false;
      });
      await _loadEnrollments();
    } on CohortApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _cohortsFailed = true;
        _cohortsLoading = false;
        _pendingLoading = false;
        _pendingError = e.message;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _cohortsFailed = true;
        _cohortsLoading = false;
        _pendingLoading = false;
        _pendingError = '待处理加载失败，请稍后重试';
      });
    }
  }

  Future<void> _loadEnrollments() async {
    try {
      final board = await _enrollmentApi.fetch();
      if (!mounted) return;
      setState(() {
        _counts = board.counts;
        _pendingLoading = false;
        _pendingError = null;
      });
    } on EnrollmentApiException catch (e) {
      if (!mounted) return;
      if (e.needsLogin || e.needsAdmin) {
        // 未登录或非管理员时拿不到报名数，待处理的下一步仍可展示。
        setState(() {
          _counts = const {};
          _pendingLoading = false;
        });
        return;
      }
      setState(() {
        _pendingLoading = false;
        _pendingError = e.message;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _pendingLoading = false;
        _pendingError = '报名数据加载失败，请稍后重试';
      });
    }
  }

  void _retryOverview() {
    if (_coursesFailed || _courseCount == null) _loadCourses();
    if (_cohortsFailed || _cohortCount == null) _loadCohorts();
  }

  bool _isPending(CohortState c) =>
      (_counts[c.id] ?? 0) > 0 || c.nextPhase != null;

  String _courseLabel(CohortState c) =>
      CourseService.byId(c.course)?.name ?? c.course;

  String _detailOf(CohortState c) {
    final parts = <String>[
      if ((_counts[c.id] ?? 0) > 0) '报名 ${_counts[c.id]} 人',
      if (c.nextPhase != null) '下一步：${c.nextPhase!.label}',
    ];
    return parts.join(' · ');
  }

  String _countText({
    required bool loading,
    required bool failed,
    required int? value,
  }) {
    if (loading) return '…';
    if (failed || value == null) return '—';
    return '$value';
  }

  void _openCohort(CohortState c) {
    final open = widget.onOpenCohort;
    if (open != null) {
      open(c.id);
    } else {
      widget.onOpenCohorts?.call();
    }
  }

  @override
  Widget build(BuildContext context) {
    final pending = [
      for (final c in _cohorts)
        if (_isPending(c)) c,
    ];
    final overviewFailed = _coursesFailed || _cohortsFailed;

    return StudioPage(
      title: '首页',
      description: '工作概览与待处理事项',
      children: [
        LayoutBuilder(
          builder: (context, constraints) {
            final columns = constraints.maxWidth >= 640 ? 2 : 1;
            const gap = 12.0;
            final cardWidth =
                (constraints.maxWidth - gap * (columns - 1)) / columns;
            return Wrap(
              spacing: gap,
              runSpacing: gap,
              children: [
                SizedBox(
                  width: cardWidth,
                  child: _StatCard(
                    label: '课程',
                    value: _countText(
                      loading: _coursesLoading,
                      failed: _coursesFailed,
                      value: _courseCount,
                    ),
                    actionLabel: '查看课程 ->',
                    onTap: widget.onOpenCourses,
                  ),
                ),
                SizedBox(
                  width: cardWidth,
                  child: _StatCard(
                    label: '班级',
                    value: _countText(
                      loading: _cohortsLoading,
                      failed: _cohortsFailed,
                      value: _cohortCount,
                    ),
                    actionLabel: '查看班级 ->',
                    onTap: widget.onOpenCohorts,
                  ),
                ),
              ],
            );
          },
        ),
        if (overviewFailed && !_coursesLoading && !_cohortsLoading)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Align(
              alignment: Alignment.centerLeft,
              child: TextButton(
                onPressed: _retryOverview,
                child: const Text('重试统计'),
              ),
            ),
          ),
        const SizedBox(height: 24),
        const SectionTitle('待处理'),
        if (_pendingLoading)
          const LoadingView('待处理加载中…')
        else if (_pendingError != null)
          ErrorView(message: _pendingError!, onRetry: _loadCohorts)
        else if (pending.isEmpty)
          const EmptyView('没有待处理事项')
        else
          Column(
            children: [
              for (final c in pending)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: _PendingRow(
                    title: '${_courseLabel(c)} · ${c.name}',
                    detail: _detailOf(c),
                    onTap: () => _openCohort(c),
                  ),
                ),
            ],
          ),
      ],
    );
  }
}

class _StatCard extends StatelessWidget {
  const _StatCard({
    required this.label,
    required this.value,
    required this.actionLabel,
    required this.onTap,
  });

  final String label;
  final String value;
  final String actionLabel;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: StudioColors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(10),
        side: const BorderSide(color: StudioColors.divider),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(10),
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                label,
                style: const TextStyle(
                  fontSize: 13,
                  color: StudioColors.muted,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                value,
                style: const TextStyle(
                  fontSize: 24,
                  fontWeight: FontWeight.w700,
                  color: StudioColors.text,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                actionLabel,
                style: const TextStyle(
                  fontSize: 13,
                  color: StudioColors.brand,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _PendingRow extends StatelessWidget {
  const _PendingRow({
    required this.title,
    required this.detail,
    required this.onTap,
  });

  final String title;
  final String detail;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: StudioColors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(10),
        side: const BorderSide(color: StudioColors.divider),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(10),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(14, 12, 10, 12),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      title,
                      style: const TextStyle(
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                        color: StudioColors.text,
                      ),
                    ),
                    if (detail.isNotEmpty) ...[
                      const SizedBox(height: 4),
                      Text(
                        detail,
                        style: const TextStyle(
                          fontSize: 12,
                          color: StudioColors.muted,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              const SizedBox(width: 8),
              const Text(
                '查看 ->',
                style: TextStyle(
                  fontSize: 13,
                  color: StudioColors.brand,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
