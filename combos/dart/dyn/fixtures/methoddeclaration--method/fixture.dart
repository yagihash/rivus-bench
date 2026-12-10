import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Mtflow_method_arg_result__dynamic_call {
  int pass(int v) {
    p('fixture.dart:12:7 Mtflow_method_arg_result__dynamic_call.pass');
    return v;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:19:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Mtflow_method_arg_result__dynamic_call();
    final r = o.pass(a);
    sink(r);
  }
}

Future<void> flow_method_arg_result__dynamic_call() async {
  p('fixture.dart:29:14 flow_method_arg_result__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Mtflow_method_arg_result__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:37:7 Mtflow_method_arg_result__dynamic_fn.pass');
    return v;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:43:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__dynamic_fn();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_method_arg_result__dynamic_fn() async {
  p('fixture.dart:52:14 flow_method_arg_result__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Mtflow_method_arg_result__fn_apply {
  int pass(int v) {
    p('fixture.dart:60:7 Mtflow_method_arg_result__fn_apply.pass');
    return v;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:66:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__fn_apply();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_method_arg_result__fn_apply() async {
  p('fixture.dart:75:14 flow_method_arg_result__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Mtctrl_1__dynamic_call {
  int pass(int v) {
    p('fixture.dart:82:7 Mtctrl_1__dynamic_call.pass');
    return v;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:89:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Mtctrl_1__dynamic_call();
    final r = o.pass(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:99:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Mtctrl_1__dynamic_fn {
  int pass(int v) {
    p('fixture.dart:107:7 Mtctrl_1__dynamic_fn.pass');
    return v;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:113:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__dynamic_fn();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Mtctrl_1__fn_apply {
  int pass(int v) {
    p('fixture.dart:130:7 Mtctrl_1__fn_apply.pass');
    return v;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:136:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__fn_apply();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:145:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Mtflow_method_arg_result_string__dynamic_call {
  String pass(String v) {
    p('fixture.dart:152:10 Mtflow_method_arg_result_string__dynamic_call.pass');
    return v;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:159:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final o = Mtflow_method_arg_result_string__dynamic_call();
    final r = o.pass(a);
    sinkString(r);
  }
}

Future<void> flow_method_arg_result_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_method_arg_result_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Mtflow_method_arg_result_string__dynamic_fn {
  String pass(String v) {
    p('fixture.dart:177:10 Mtflow_method_arg_result_string__dynamic_fn.pass');
    return v;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:183:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__dynamic_fn();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_method_arg_result_string__dynamic_fn() async {
  p('fixture.dart:192:14 flow_method_arg_result_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Mtflow_method_arg_result_string__fn_apply {
  String pass(String v) {
    p('fixture.dart:200:10 Mtflow_method_arg_result_string__fn_apply.pass');
    return v;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:206:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__fn_apply();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_method_arg_result_string__fn_apply() async {
  p('fixture.dart:215:14 flow_method_arg_result_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Mtctrl_2__dynamic_call {
  String pass(String v) {
    p('fixture.dart:222:10 Mtctrl_2__dynamic_call.pass');
    return v;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:229:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final o = Mtctrl_2__dynamic_call();
    final r = o.pass(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Mtctrl_2__dynamic_fn {
  String pass(String v) {
    p('fixture.dart:247:10 Mtctrl_2__dynamic_fn.pass');
    return v;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:253:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__dynamic_fn();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:262:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Mtctrl_2__fn_apply {
  String pass(String v) {
    p('fixture.dart:270:10 Mtctrl_2__fn_apply.pass');
    return v;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__fn_apply();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:285:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg_result__dynamic_call': flow_method_arg_result__dynamic_call, 'flow_method_arg_result__dynamic_fn': flow_method_arg_result__dynamic_fn, 'flow_method_arg_result__fn_apply': flow_method_arg_result__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_method_arg_result_string__dynamic_call': flow_method_arg_result_string__dynamic_call, 'flow_method_arg_result_string__dynamic_fn': flow_method_arg_result_string__dynamic_fn, 'flow_method_arg_result_string__fn_apply': flow_method_arg_result_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
