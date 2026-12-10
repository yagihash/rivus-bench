import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__dynamic_call(int v, int w, int c) {
  p('fixture.dart:11:5 fflow_return_early__dynamic_call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:20:15 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__dynamic_call(a, b, c);
    return r;
  }
}

Future<void> flow_return_early__dynamic_call() async {
  p('fixture.dart:31:14 flow_return_early__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int fflow_return_early__dynamic_fn(int v, int w, int c) {
  p('fixture.dart:39:5 fflow_return_early__dynamic_fn');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:47:13 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__dynamic_fn(a, b, c);
  return r;
}

Future<void> flow_return_early__dynamic_fn() async {
  p('fixture.dart:57:14 flow_return_early__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int fflow_return_early__fn_apply(int v, int w, int c) {
  p('fixture.dart:65:5 fflow_return_early__fn_apply');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:73:13 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__fn_apply(a, b, c);
  return r;
}

Future<void> flow_return_early__fn_apply() async {
  p('fixture.dart:83:14 flow_return_early__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

int fflow_return_cond__dynamic_call(int v, int w, int c) {
  p('fixture.dart:90:5 fflow_return_cond__dynamic_call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:99:15 CtxDynI.m');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__dynamic_call(a, b, c);
    return r;
  }
}

Future<void> flow_return_cond__dynamic_call() async {
  p('fixture.dart:110:14 flow_return_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int fflow_return_cond__dynamic_fn(int v, int w, int c) {
  p('fixture.dart:118:5 fflow_return_cond__dynamic_fn');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:126:13 ctxDynFnI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__dynamic_fn(a, b, c);
  return r;
}

Future<void> flow_return_cond__dynamic_fn() async {
  p('fixture.dart:136:14 flow_return_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int fflow_return_cond__fn_apply(int v, int w, int c) {
  p('fixture.dart:144:5 fflow_return_cond__fn_apply');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:152:13 ctxApplyI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__fn_apply(a, b, c);
  return r;
}

Future<void> flow_return_cond__fn_apply() async {
  p('fixture.dart:162:14 flow_return_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

int fctrl_1__dynamic_call(int v, int w, int c) {
  p('fixture.dart:169:5 fctrl_1__dynamic_call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:178:15 CtxDynC.m');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__dynamic_call(a, b, c);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:189:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int fctrl_1__dynamic_fn(int v, int w, int c) {
  p('fixture.dart:197:5 fctrl_1__dynamic_fn');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:205:13 ctxDynFnC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__dynamic_fn(a, b, c);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:215:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int fctrl_1__fn_apply(int v, int w, int c) {
  p('fixture.dart:223:5 fctrl_1__fn_apply');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:231:13 ctxApplyC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__fn_apply(a, b, c);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:241:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__dynamic_call': flow_return_early__dynamic_call, 'flow_return_early__dynamic_fn': flow_return_early__dynamic_fn, 'flow_return_early__fn_apply': flow_return_early__fn_apply, 'flow_return_cond__dynamic_call': flow_return_cond__dynamic_call, 'flow_return_cond__dynamic_fn': flow_return_cond__dynamic_fn, 'flow_return_cond__fn_apply': flow_return_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
