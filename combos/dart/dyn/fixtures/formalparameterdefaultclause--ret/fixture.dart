import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int growflow_default_kept_arg__dynamic_call(int x, [int y = -5]) {
  p('fixture.dart:11:5 growflow_default_kept_arg__dynamic_call');
  return x + y;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__dynamic_call(a);
    final r2 = growflow_default_kept_arg__dynamic_call(-5, b);
    final r = r1 + r2;
    return r;
  }
}

Future<void> flow_default_kept_arg__dynamic_call() async {
  p('fixture.dart:29:14 flow_default_kept_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int growflow_default_kept_arg__dynamic_fn(int x, [int y = -5]) {
  p('fixture.dart:37:5 growflow_default_kept_arg__dynamic_fn');
  return x + y;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__dynamic_fn(a);
  final r2 = growflow_default_kept_arg__dynamic_fn(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> flow_default_kept_arg__dynamic_fn() async {
  p('fixture.dart:53:14 flow_default_kept_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int growflow_default_kept_arg__fn_apply(int x, [int y = -5]) {
  p('fixture.dart:61:5 growflow_default_kept_arg__fn_apply');
  return x + y;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:66:13 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__fn_apply(a);
  final r2 = growflow_default_kept_arg__fn_apply(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> flow_default_kept_arg__fn_apply() async {
  p('fixture.dart:77:14 flow_default_kept_arg__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

int growctrl_1__dynamic_call(int x, [int y = -5]) {
  p('fixture.dart:84:5 growctrl_1__dynamic_call');
  return x + y;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:90:15 CtxDynC.m');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__dynamic_call(a);
    final r2 = growctrl_1__dynamic_call(-5, b);
    final r = r1 + r2;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:102:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int growctrl_1__dynamic_fn(int x, [int y = -5]) {
  p('fixture.dart:110:5 growctrl_1__dynamic_fn');
  return x + y;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:115:13 ctxDynFnC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__dynamic_fn(a);
  final r2 = growctrl_1__dynamic_fn(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int growctrl_1__fn_apply(int x, [int y = -5]) {
  p('fixture.dart:134:5 growctrl_1__fn_apply');
  return x + y;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:139:13 ctxApplyC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__fn_apply(a);
  final r2 = growctrl_1__fn_apply(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:150:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg__dynamic_call': flow_default_kept_arg__dynamic_call, 'flow_default_kept_arg__dynamic_fn': flow_default_kept_arg__dynamic_fn, 'flow_default_kept_arg__fn_apply': flow_default_kept_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
