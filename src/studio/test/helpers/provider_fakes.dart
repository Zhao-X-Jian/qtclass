import 'package:qtclass_studio/models/cohort_state.dart';
import 'package:qtclass_studio/models/enrollment.dart';
import 'package:qtclass_studio/services/cohort_api.dart';
import 'package:qtclass_studio/services/enrollment_api.dart';

/// 测试桩：不走网络的班级 API。
class FakeCohortApi extends CohortApi {
  FakeCohortApi({List<CohortState>? cohorts, this.fetchError, this.writeError})
    : cohorts = cohorts ?? [],
      super();

  List<CohortState> cohorts;
  final CohortApiException? fetchError;
  final CohortApiException? writeError;
  int fetchCalls = 0;
  final List<CohortState> written = [];

  @override
  Future<List<CohortState>> fetch() async {
    fetchCalls++;
    if (fetchError != null) throw fetchError!;
    return List.of(cohorts);
  }

  @override
  Future<CohortState> writeBack(CohortState state) async {
    written.add(state);
    if (writeError != null) throw writeError!;
    cohorts = [for (final c in cohorts) c.id == state.id ? state : c];
    return state;
  }
}

/// 测试桩：不走网络的报名后台 API。
class FakeEnrollmentApi extends EnrollmentApi {
  FakeEnrollmentApi({this.board, this.error});

  final EnrollmentBoard? board;
  final EnrollmentApiException? error;
  int calls = 0;

  @override
  Future<EnrollmentBoard> fetch({String? cohortId}) async {
    calls++;
    if (error != null) throw error!;
    return board ?? EnrollmentBoard.empty;
  }
}
