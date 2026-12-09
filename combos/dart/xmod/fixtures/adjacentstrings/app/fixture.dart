import 'package:rivus_bench_rt/rt.dart';
import 'package:xmod_lib/carrier.dart' as carrier;

void fixture() {
  p('app/fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_joined__xmod() {
  p('app/fixture.dart:11:6 flow_joined__xmod');
  final ctxS = source();
  carrier.ctxXmodI(ctxS);
}

void ctrl_1__xmod() {
  p('app/fixture.dart:17:6 ctrl_1__xmod');
  final ctxS = source();
  carrier.ctxXmodC(ctxS);
}

void flow_joined_string__xmod() {
  p('app/fixture.dart:23:6 flow_joined_string__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSI(ctxS);
}

void ctrl_2__xmod() {
  p('app/fixture.dart:29:6 ctrl_2__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSC(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_joined__xmod': flow_joined__xmod, 'ctrl_1__xmod': ctrl_1__xmod, 'flow_joined_string__xmod': flow_joined_string__xmod, 'ctrl_2__xmod': ctrl_2__xmod};
