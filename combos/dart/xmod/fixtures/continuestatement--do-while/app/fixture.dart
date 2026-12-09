import 'package:rivus_bench_rt/rt.dart';
import 'package:xmod_lib/carrier.dart' as carrier;

void fixture() {
  p('app/fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_continue_do_after__xmod() {
  p('app/fixture.dart:11:6 flow_continue_do_after__xmod');
  final ctxS = source();
  carrier.ctxXmodE(ctxS);
}

void flow_continue_do_cond__xmod() {
  p('app/fixture.dart:17:6 flow_continue_do_cond__xmod');
  final ctxS = source();
  carrier.ctxXmodI(ctxS);
}

void ctrl_1__xmod() {
  p('app/fixture.dart:23:6 ctrl_1__xmod');
  final ctxS = source();
  carrier.ctxXmodC(ctxS);
}

void flow_continue_do_after_string__xmod() {
  p('app/fixture.dart:29:6 flow_continue_do_after_string__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSE(ctxS);
}

void ctrl_2__xmod() {
  p('app/fixture.dart:35:6 ctrl_2__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSC(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_do_after__xmod': flow_continue_do_after__xmod, 'flow_continue_do_cond__xmod': flow_continue_do_cond__xmod, 'ctrl_1__xmod': ctrl_1__xmod, 'flow_continue_do_after_string__xmod': flow_continue_do_after_string__xmod, 'ctrl_2__xmod': ctrl_2__xmod};
