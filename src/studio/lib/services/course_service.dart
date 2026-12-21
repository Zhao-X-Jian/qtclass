import 'dart:convert';

import 'package:flutter/foundation.dart' show visibleForTesting;
import 'package:http/http.dart' as http;

import '../models/course.dart';
import 'provider_config.dart';

/// 课程目录服务 — 课程列表与详情的只读数据源。
///
/// 数据源是 provider 的 `GET /courses`（qtclass provider 聚合课程云实体）。
/// 本服务不打包本地目录副本：拉不到就抛 [CourseServiceException]，由界面提示重试。
class CourseService {
  static Map<String, Course> _courses = const {};

  static List<Course> get all => _courses.values.toList();

  static Course? byId(String id) => _courses[id];

  static bool get loaded => _courses.isNotEmpty;

  static String defaultBaseUrl() => ProviderConfig.baseUrl;

  /// 加载课程目录：GET `<base>/courses`。[apiUrl] 覆盖基址。
  static Future<void> load({String? apiUrl}) async {
    final base = ProviderConfig.resolveBase(apiUrl);
    if (base.isEmpty) {
      _courses = const {};
      return;
    }
    final http.Response resp;
    try {
      resp = await http
          .get(ProviderConfig.uri('/courses', baseUrl: base))
          .timeout(const Duration(seconds: 30));
    } catch (_) {
      _courses = const {};
      throw const CourseServiceException('课程加载失败，请检查网络后重试');
    }
    if (resp.statusCode != 200) {
      _courses = const {};
      throw CourseServiceException('课程加载失败（HTTP ${resp.statusCode}）');
    }
    try {
      _fromJson(
        jsonDecode(utf8.decode(resp.bodyBytes)) as Map<String, dynamic>,
      );
    } catch (_) {
      _courses = const {};
      throw const CourseServiceException('课程载荷格式不对');
    }
  }

  /// 测试注入：用 JSON 文本直接填充目录，不走网络与资产。
  @visibleForTesting
  static void loadFromJson(String raw) {
    _fromJson(jsonDecode(raw) as Map<String, dynamic>);
  }

  static void _fromJson(Map<String, dynamic> json) {
    _courses = {
      for (final c in json['courses'] as List<dynamic>)
        (c as Map<String, dynamic>)['id'] as String: Course.fromJson(c),
    };
  }
}

/// 课程目录加载失败（网络错误、非 200 或载荷格式不对）。
class CourseServiceException implements Exception {
  const CourseServiceException(this.message);

  final String message;

  @override
  String toString() => message;
}
