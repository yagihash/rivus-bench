import 'package:rivus_bench_rt/rt.dart';
import 'package:xmod_lib/carrier.dart' as carrier;

void fixture() {
  p('app/fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

T sameg<T>(T v) {
  p('app/fixture.dart:11:3 sameg');
  return v;
}

void flow_ref_call__xmod() {
  p('app/fixture.dart:16:6 flow_ref_call__xmod');
  final ctxS = source();
  carrier.ctxXmodE(ctxS);
}

void ctrl_1__xmod() {
  p('app/fixture.dart:22:6 ctrl_1__xmod');
  final ctxS = source();
  carrier.ctxXmodC(ctxS);
}

void flow_ref_call_string__xmod() {
  p('app/fixture.dart:28:6 flow_ref_call_string__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSE(ctxS);
}

void ctrl_2__xmod() {
  p('app/fixture.dart:34:6 ctrl_2__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSC(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ref_call__xmod': flow_ref_call__xmod, 'ctrl_1__xmod': ctrl_1__xmod, 'flow_ref_call_string__xmod': flow_ref_call_string__xmod, 'ctrl_2__xmod': ctrl_2__xmod};
