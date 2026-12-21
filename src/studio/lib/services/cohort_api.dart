import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/cohort_state.dart';
import 'auth_api.dart';
import 'provider_config.dart';

/// 班级数据源：读 `GET /cohorts`（公开），写 `PUT /admin/cohorts/{id}`（管理员）。
///
/// 写回只发送可编辑字段（状态与开班/限额/窗口/条件），班级的其余字段
/// （signup / note / sections 等）由学习云 Class 原样保留。
/// 状态三态只进不退、逐级迁移的最终守卫在学习云，客户端只给相邻下一步。
class CohortApi implements CohortSink {
  CohortApi({
    http.Client? client,
    String? baseUrl,
    Future<String?> Function()? tokenProvider,
  }) : _client = client ?? http.Client(),
       _tokenProvider = tokenProvider ?? AuthApi.token,
       baseUrl = ProviderConfig.resolveBase(baseUrl);

  final http.Client _client;
  final Future<String?> Function() _tokenProvider;
  final String baseUrl;

  /// 取班级表（学习云 Class，经 provider `GET /cohorts` 原样下发）。
  Future<List<CohortState>> fetch() async {
    final resp = await _client
        .get(ProviderConfig.uri('/cohorts', baseUrl: baseUrl))
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw CohortApiException(
        '班级加载失败（HTTP ${resp.statusCode}）',
        resp.statusCode,
      );
    }
    final data = jsonDecode(utf8.decode(resp.bodyBytes));
    if (data is! List) {
      throw const CohortApiException('班级载荷格式不对');
    }
    return [
      for (final item in data)
        if (item is Map) CohortState.fromJson(Map<String, dynamic>.from(item)),
    ];
  }

  /// 写回一个班级，返回 provider 落盘后的班级对象。
  @override
  Future<CohortState> writeBack(CohortState state) async {
    final token = await _tokenProvider();
    if (token == null || token.isEmpty) {
      throw const CohortApiException('未登录：修改班级需要管理员账号', 401);
    }
    final resp = await _client
        .put(
          ProviderConfig.uri(
            '/admin/cohorts/${Uri.encodeComponent(state.id)}',
            baseUrl: baseUrl,
          ),
          headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer $token',
          },
          body: jsonEncode({
            'status': state.phase.name,
            'start': state.start ?? '',
            'quota': state.quota ?? '',
            'window': state.window ?? '',
            'apply': state.apply ?? '',
          }),
        )
        .timeout(const Duration(seconds: 20));
    if (resp.statusCode != 200) {
      throw CohortApiException(_errorMessage(resp), resp.statusCode);
    }
    final data = jsonDecode(utf8.decode(resp.bodyBytes));
    if (data is! Map) {
      throw const CohortApiException('班级写回响应格式不对', 200);
    }
    return CohortState.fromJson(Map<String, dynamic>.from(data));
  }

  String _errorMessage(http.Response resp) {
    var server = '';
    try {
      final body = jsonDecode(utf8.decode(resp.bodyBytes));
      if (body is Map && body['error'] is String) {
        server = body['error'] as String;
      }
    } on FormatException {
      // 非 JSON 错误体按状态码兜底
    }
    switch (resp.statusCode) {
      case 400:
        return server == 'invalid status' ? '班级状态不合法' : '班级字段不合法';
      case 401:
        return '登录已失效，请重新登录';
      case 403:
        return '当前账号不是管理员，不能修改班级';
      case 404:
        return '班级不存在';
      case 409:
        return '班级状态只能向前逐级迁移';
      case 500:
        return '班级保存失败，请稍后重试';
      case 503:
        return '内容服务暂不可用，请稍后重试';
      default:
        return '班级保存失败（HTTP ${resp.statusCode}）';
    }
  }
}

class CohortApiException implements Exception {
  const CohortApiException(this.message, [this.status = 0]);

  final String message;
  final int status;

  bool get needsLogin => status == 401;
  bool get needsAdmin => status == 403;

  @override
  String toString() => message;
}
