import 'package:rivus_bench_rt/rt.dart';
import 'package:xmod_lib/carrier.dart' as carrier;

void fixture() {
  p('app/fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_type_test__xmod() {
  p('app/fixture.dart:11:6 flow_type_test__xmod');
  final ctxS = source();
  carrier.ctxXmodI(ctxS);
}

void ctrl_1__xmod() {
  p('app/fixture.dart:17:6 ctrl_1__xmod');
  final ctxS = source();
  carrier.ctxXmodC(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_type_test__xmod': flow_type_test__xmod, 'ctrl_1__xmod': ctrl_1__xmod};
