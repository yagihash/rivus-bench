import 'package:rivus_bench_rt/rt.dart';
import 'package:xmod_lib/carrier.dart' as carrier;

void fixture() {
  p('app/fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_extension_on_sub_method_arg__xmod() {
  p('app/fixture.dart:11:6 flow_extension_on_sub_method_arg__xmod');
  final ctxS = source();
  carrier.ctxXmodE(ctxS);
}

void ctrl_1__xmod() {
  p('app/fixture.dart:17:6 ctrl_1__xmod');
  final ctxS = source();
  carrier.ctxXmodC(ctxS);
}

void flow_extension_on_sub_method_arg_string__xmod() {
  p('app/fixture.dart:23:6 flow_extension_on_sub_method_arg_string__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSE(ctxS);
}

void ctrl_2__xmod() {
  p('app/fixture.dart:29:6 ctrl_2__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSC(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_on_sub_method_arg__xmod': flow_extension_on_sub_method_arg__xmod, 'ctrl_1__xmod': ctrl_1__xmod, 'flow_extension_on_sub_method_arg_string__xmod': flow_extension_on_sub_method_arg_string__xmod, 'ctrl_2__xmod': ctrl_2__xmod};
