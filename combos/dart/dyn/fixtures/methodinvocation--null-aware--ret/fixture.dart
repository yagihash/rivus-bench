import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg__dynamic_call {
  int m(int a) {
    p('fixture.dart:12:7 Fxflow_null_aware_arg__dynamic_call.m');
    return a;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:19:15 CtxDynE.m');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__dynamic_call();
    final Fxflow_null_aware_arg__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

Future<void> flow_null_aware_arg__dynamic_call() async {
  p('fixture.dart:31:14 flow_null_aware_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_arg__dynamic_fn {
  int m(int a) {
    p('fixture.dart:40:7 Fxflow_null_aware_arg__dynamic_fn.m');
    return a;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxDynFnE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__dynamic_fn();
  final Fxflow_null_aware_arg__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_arg__dynamic_fn() async {
  p('fixture.dart:57:14 flow_null_aware_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_arg__fn_apply {
  int m(int a) {
    p('fixture.dart:66:7 Fxflow_null_aware_arg__fn_apply.m');
    return a;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:72:13 ctxApplyE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__fn_apply();
  final Fxflow_null_aware_arg__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_arg__fn_apply() async {
  p('fixture.dart:83:14 flow_null_aware_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Fxflow_null_aware_cond__dynamic_call {
  int m(int a) {
    p('fixture.dart:91:7 Fxflow_null_aware_cond__dynamic_call.m');
    return a;
  }
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:98:15 CtxDynI.m');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__dynamic_call();
    final Fxflow_null_aware_cond__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

Future<void> flow_null_aware_cond__dynamic_call() async {
  p('fixture.dart:110:14 flow_null_aware_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__dynamic_fn {
  int m(int a) {
    p('fixture.dart:119:7 Fxflow_null_aware_cond__dynamic_fn.m');
    return a;
  }
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:125:13 ctxDynFnI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__dynamic_fn();
  final Fxflow_null_aware_cond__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_cond__dynamic_fn() async {
  p('fixture.dart:136:14 flow_null_aware_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__fn_apply {
  int m(int a) {
    p('fixture.dart:145:7 Fxflow_null_aware_cond__fn_apply.m');
    return a;
  }
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:151:13 ctxApplyI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__fn_apply();
  final Fxflow_null_aware_cond__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> flow_null_aware_cond__fn_apply() async {
  p('fixture.dart:162:14 flow_null_aware_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class Fxctrl_1__dynamic_call {
  int m(int a) {
    p('fixture.dart:170:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:177:15 CtxDynC.m');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__dynamic_call();
    final Fxctrl_1__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:189:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxctrl_1__dynamic_fn {
  int m(int a) {
    p('fixture.dart:198:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:204:13 ctxDynFnC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__dynamic_fn();
  final Fxctrl_1__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:215:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxctrl_1__fn_apply {
  int m(int a) {
    p('fixture.dart:224:7 Fxctrl_1__fn_apply.m');
    return a;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:230:13 ctxApplyC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__fn_apply();
  final Fxctrl_1__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:241:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__dynamic_call': flow_null_aware_arg__dynamic_call, 'flow_null_aware_arg__dynamic_fn': flow_null_aware_arg__dynamic_fn, 'flow_null_aware_arg__fn_apply': flow_null_aware_arg__fn_apply, 'flow_null_aware_cond__dynamic_call': flow_null_aware_cond__dynamic_call, 'flow_null_aware_cond__dynamic_fn': flow_null_aware_cond__dynamic_fn, 'flow_null_aware_cond__fn_apply': flow_null_aware_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
