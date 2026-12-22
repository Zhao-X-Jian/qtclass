import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtclass_studio/models/cohort_state.dart';
import 'package:qtclass_studio/services/cohort_api.dart';

CohortApi apiWith(
  MockClient client, {
  String? token = 'jwt-1',
  String baseUrl = 'http://gw/qtclass',
}) => CohortApi(
  client: client,
  baseUrl: baseUrl,
  tokenProvider: () async => token,
);

final _cohorts = [
  {
    'id': 'demo-1',
    'course': 'demo-code',
    'name': '首期',
    'status': 'running',
    'start': '示例开班日',
    'quota': '免费 3~5 名',
    'signup': {'label': '示例入口', 'href': 'https://example.com/entry'},
  },
];

void main() {
  group('CohortApi', () {
    test('fetch 解析 provider 班级载荷（status → phase，忽略未知字段）', () async {
      late http.Request seen;
      final client = MockClient((req) async {
        seen = req;
        return http.Response(
          jsonEncode(_cohorts),
          200,
          headers: {'content-type': 'application/json'},
        );
      });

      final rows = await apiWith(client, token: null).fetch();

      expect(seen.url.path, '/qtclass/cohorts');
      expect(rows, hasLength(1));
      expect(rows.single.id, 'demo-1');
      expect(rows.single.course, 'demo-code');
      expect(rows.single.phase, CohortPhase.running);
      expect(rows.single.quota, '免费 3~5 名');
    });

    test('fetch 非 200 报错，不冒充空列表', () async {
      final client = MockClient((_) async => http.Response('', 503));
      await expectLater(
        apiWith(client).fetch(),
        throwsA(
          isA<CohortApiException>().having((e) => e.status, 'status', 503),
        ),
      );
    });

    test('writeBack 走 PUT /admin/cohorts/{id}，带 Bearer 与可编辑字段', () async {
      late http.Request seen;
      final client = MockClient((req) async {
        seen = req;
        return http.Response(
          jsonEncode({
            ..._cohorts.first,
            'status': 'closed',
            'quota': '免费 2 名',
          }),
          200,
          headers: {'content-type': 'application/json'},
        );
      });

      final saved = await apiWith(client).writeBack(
        const CohortState(
          id: 'demo-1',
          course: 'demo-code',
          name: '首期',
          phase: CohortPhase.closed,
          quota: '免费 2 名',
        ),
      );

      expect(seen.method, 'PUT');
      expect(seen.url.path, '/qtclass/admin/cohorts/demo-1');
      expect(seen.headers['Authorization'], 'Bearer jwt-1');
      final body = jsonDecode(seen.body) as Map<String, dynamic>;
      expect(body['status'], 'closed');
      expect(body['quota'], '免费 2 名');
      expect(body['start'], '');
      expect(body['window'], '');
      expect(body['apply'], '');
      expect(saved.phase, CohortPhase.closed);
    });

    test('没登录直接抛 401，不发请求', () async {
      var called = false;
      final client = MockClient((_) async {
        called = true;
        return http.Response('{}', 200);
      });

      await expectLater(
        apiWith(client, token: null).writeBack(
          const CohortState(
            id: 'demo-1',
            course: 'demo-code',
            name: '首期',
            phase: CohortPhase.running,
          ),
        ),
        throwsA(
          isA<CohortApiException>().having(
            (e) => e.needsLogin,
            'needsLogin',
            true,
          ),
        ),
      );
      expect(called, isFalse);
    });

    test('403 / 409 文案说清原因', () async {
      final forbidden = MockClient(
        (_) async => http.Response('{"error":"admin required"}', 403),
      );
      await expectLater(
        apiWith(forbidden).writeBack(
          const CohortState(
            id: 'demo-1',
            course: 'demo-code',
            name: '首期',
            phase: CohortPhase.running,
          ),
        ),
        throwsA(
          isA<CohortApiException>()
              .having((e) => e.needsAdmin, 'needsAdmin', true)
              .having((e) => e.message, 'message', contains('不是管理员')),
        ),
      );

      final conflict = MockClient(
        (_) async =>
            http.Response('{"error":"invalid status transition"}', 409),
      );
      await expectLater(
        apiWith(conflict).writeBack(
          const CohortState(
            id: 'demo-1',
            course: 'demo-code',
            name: '首期',
            phase: CohortPhase.running,
          ),
        ),
        throwsA(
          isA<CohortApiException>()
              .having((e) => e.status, 'status', 409)
              .having((e) => e.message, 'message', contains('逐级迁移')),
        ),
      );
    });
  });
}
