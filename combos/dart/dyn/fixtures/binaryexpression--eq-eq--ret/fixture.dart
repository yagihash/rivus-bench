import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int kflow_left__dynamic_call(int v) {
  p('fixture.dart:11:5 kflow_left__dynamic_call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:19:15 CtxDynI.m');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__dynamic_call(l0);
    final rr = kflow_left__dynamic_call(r0);
    final r = l == rr;
    return r ? 1 : 0;
  }
}

Future<void> flow_left__dynamic_call() async {
  p('fixture.dart:31:14 flow_left__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int kflow_left__dynamic_fn(int v) {
  p('fixture.dart:39:5 kflow_left__dynamic_fn');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:46:13 ctxDynFnI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__dynamic_fn(l0);
  final rr = kflow_left__dynamic_fn(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> flow_left__dynamic_fn() async {
  p('fixture.dart:57:14 flow_left__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int kflow_left__fn_apply(int v) {
  p('fixture.dart:65:5 kflow_left__fn_apply');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:72:13 ctxApplyI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__fn_apply(l0);
  final rr = kflow_left__fn_apply(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> flow_left__fn_apply() async {
  p('fixture.dart:83:14 flow_left__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

int kctrl_1__dynamic_call(int v) {
  p('fixture.dart:90:5 kctrl_1__dynamic_call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:98:15 CtxDynC.m');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__dynamic_call(l0);
    final rr = kctrl_1__dynamic_call(r0);
    final r = l == rr;
    return r ? 1 : 0;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:110:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int kctrl_1__dynamic_fn(int v) {
  p('fixture.dart:118:5 kctrl_1__dynamic_fn');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:125:13 ctxDynFnC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__dynamic_fn(l0);
  final rr = kctrl_1__dynamic_fn(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:136:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int kctrl_1__fn_apply(int v) {
  p('fixture.dart:144:5 kctrl_1__fn_apply');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:151:13 ctxApplyC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__fn_apply(l0);
  final rr = kctrl_1__fn_apply(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:162:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__dynamic_call': flow_left__dynamic_call, 'flow_left__dynamic_fn': flow_left__dynamic_fn, 'flow_left__fn_apply': flow_left__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
