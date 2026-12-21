/// 班级状态动作 — cohort 正本在学习云 `Class`（`GET /cohorts` 原样下发），
/// studio 是它的编辑面，写回走 `PUT /admin/cohorts/{id}`。
///
/// 三态与 provider `status` 对齐：招生中 → 进行中 → 已结课，**只进不退、逐级迁移**；
/// 开班日期 / 限额 / 报名窗口 / 报名条件为可编辑字段，无事实留空、不编。
/// 写回通道见 [CohortSink]，落地实现是 `services/cohort_api.dart` 的 `CohortApi`。
///
/// 归位（v0.2.0）：状态与动作挂在 lite 对象上，不另立对象目录，见 ROADMAP「班级状态动作」。
class CohortState {
  /// 对齐 lite cohorts 的 id，如 `ai-programming-1`。
  final String id;

  /// 课程名（对齐 lite 的 course 字段）。
  final String course;

  /// 期名，如「首期」。
  final String name;

  /// 当前状态。
  final CohortPhase phase;

  /// 开班日期，如「11 月 25 日」；无事实为 null。
  final String? start;

  /// 限额，如「免费 3~5 名」；无事实为 null。
  final String? quota;

  /// 报名窗口，如「免费班 11 月 23 日起开放」；无事实为 null。
  final String? window;

  /// 报名条件（交成品口径）；无事实为 null。
  final String? apply;

  const CohortState({
    required this.id,
    required this.course,
    required this.name,
    required this.phase,
    this.start,
    this.quota,
    this.window,
    this.apply,
  });

  /// 相邻下一步状态；已结课无下一步。
  CohortPhase? get nextPhase {
    const order = [
      CohortPhase.recruiting,
      CohortPhase.running,
      CohortPhase.closed,
    ];
    final i = order.indexOf(phase);
    return (i >= 0 && i < order.length - 1) ? order[i + 1] : null;
  }

  /// 相邻向前迁移合法吗：招生中→进行中→已结课；回退与跳级都不允许。
  bool canTransitionTo(CohortPhase to) => nextPhase == to;

  /// 执行迁移；非法返回 null（调用方据此提示，不抛异常）。
  CohortState? transitionTo(CohortPhase to) => canTransitionTo(to)
      ? CohortState(
          id: id,
          course: course,
          name: name,
          phase: to,
          start: start,
          quota: quota,
          window: window,
          apply: apply,
        )
      : null;

  /// 从 JSON 构造；无事实字段缺省 null。
  /// 状态取 provider 的 `status`（兼容旧字段名 `phase`）。
  factory CohortState.fromJson(Map<String, dynamic> json) => CohortState(
    id: json['id'] as String,
    course: json['course'] as String? ?? '',
    name: json['name'] as String? ?? '',
    phase: _parsePhase(json['status'] ?? json['phase']),
    start: json['start'] as String?,
    quota: json['quota'] as String?,
    window: json['window'] as String?,
    apply: json['apply'] as String?,
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'course': course,
    'name': name,
    'status': phase.name,
    if (start != null) 'start': start,
    if (quota != null) 'quota': quota,
    if (window != null) 'window': window,
    if (apply != null) 'apply': apply,
  };
}

CohortPhase _parsePhase(Object? raw) => CohortPhase.values.firstWhere(
  (e) => e.name == raw,
  orElse: () => CohortPhase.recruiting,
);

/// 班级三态（标签与 lite 的 COHORT_STATUS_LABEL 一致）。
enum CohortPhase {
  recruiting('招生中'),
  running('进行中'),
  closed('已结课');

  const CohortPhase(this.label);

  /// 中文标签。
  final String label;
}

/// 回灌通道：写回班级并返回服务端落盘后的状态；失败抛异常，调用方提示。
abstract class CohortSink {
  Future<CohortState> writeBack(CohortState state);
}
