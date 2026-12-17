import 'package:rivus_bench_rt/rt.dart';
import 'package:xmod_lib/carrier.dart' as carrier;

void fixture() {
  p('app/fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_fn_arg_result__xmod() {
  p('app/fixture.dart:11:6 flow_fn_arg_result__xmod');
  final ctxS = source();
  carrier.ctxXmodE(ctxS);
}

void ctrl_1__xmod() {
  p('app/fixture.dart:17:6 ctrl_1__xmod');
  final ctxS = source();
  carrier.ctxXmodC(ctxS);
}

void flow_fn_arg_result_string__xmod() {
  p('app/fixture.dart:23:6 flow_fn_arg_result_string__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSE(ctxS);
}

void ctrl_2__xmod() {
  p('app/fixture.dart:29:6 ctrl_2__xmod');
  final ctxS = sourceString();
  carrier.ctxXmodSC(ctxS);
}

void flow_fn_arg_result__xmod_deep() {
  p('app/fixture.dart:35:6 flow_fn_arg_result__xmod_deep');
  final ctxS = source();
  carrier.ctxXmodDeepE(ctxS);
}

void flow_fn_arg_result__xmod_method() {
  p('app/fixture.dart:41:6 flow_fn_arg_result__xmod_method');
  final ctxS = source();
  final ctxC = carrier.ClientE();
  ctxC.open(ctxS);
}

void ctrl_1__xmod_deep() {
  p('app/fixture.dart:48:6 ctrl_1__xmod_deep');
  final ctxS = source();
  carrier.ctxXmodDeepC(ctxS);
}

void ctrl_1__xmod_method() {
  p('app/fixture.dart:54:6 ctrl_1__xmod_method');
  final ctxS = source();
  final ctxC = carrier.ClientC();
  ctxC.open(ctxS);
}

void flow_fn_arg_result_string__xmod_deep() {
  p('app/fixture.dart:61:6 flow_fn_arg_result_string__xmod_deep');
  final ctxS = sourceString();
  carrier.ctxXmodDeepSE(ctxS);
}

void flow_fn_arg_result_string__xmod_method() {
  p('app/fixture.dart:67:6 flow_fn_arg_result_string__xmod_method');
  final ctxS = sourceString();
  final ctxC = carrier.ClientSE();
  ctxC.open(ctxS);
}

void ctrl_2__xmod_deep() {
  p('app/fixture.dart:74:6 ctrl_2__xmod_deep');
  final ctxS = sourceString();
  carrier.ctxXmodDeepSC(ctxS);
}

void ctrl_2__xmod_method() {
  p('app/fixture.dart:80:6 ctrl_2__xmod_method');
  final ctxS = sourceString();
  final ctxC = carrier.ClientSC();
  ctxC.open(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__xmod': flow_fn_arg_result__xmod, 'ctrl_1__xmod': ctrl_1__xmod, 'flow_fn_arg_result_string__xmod': flow_fn_arg_result_string__xmod, 'ctrl_2__xmod': ctrl_2__xmod, 'flow_fn_arg_result__xmod_deep': flow_fn_arg_result__xmod_deep, 'flow_fn_arg_result__xmod_method': flow_fn_arg_result__xmod_method, 'ctrl_1__xmod_deep': ctrl_1__xmod_deep, 'ctrl_1__xmod_method': ctrl_1__xmod_method, 'flow_fn_arg_result_string__xmod_deep': flow_fn_arg_result_string__xmod_deep, 'flow_fn_arg_result_string__xmod_method': flow_fn_arg_result_string__xmod_method, 'ctrl_2__xmod_deep': ctrl_2__xmod_deep, 'ctrl_2__xmod_method': ctrl_2__xmod_method};
