import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int area2flow_named_h__dynamic_call({int w = 0, int h = 0}) {
  p('fixture.dart:11:5 area2flow_named_h__dynamic_call');
  return h + w;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__dynamic_call(h: a, w: b);
    return r;
  }
}

Future<void> flow_named_h__dynamic_call() async {
  p('fixture.dart:27:14 flow_named_h__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int area2flow_named_h__dynamic_fn({int w = 0, int h = 0}) {
  p('fixture.dart:35:5 area2flow_named_h__dynamic_fn');
  return h + w;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:40:13 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__dynamic_fn(h: a, w: b);
  return r;
}

Future<void> flow_named_h__dynamic_fn() async {
  p('fixture.dart:49:14 flow_named_h__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int area2flow_named_h__fn_apply({int w = 0, int h = 0}) {
  p('fixture.dart:57:5 area2flow_named_h__fn_apply');
  return h + w;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__fn_apply(h: a, w: b);
  return r;
}

Future<void> flow_named_h__fn_apply() async {
  p('fixture.dart:71:14 flow_named_h__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

int area2ctrl_1__dynamic_call({int w = 0, int h = 0}) {
  p('fixture.dart:78:5 area2ctrl_1__dynamic_call');
  return h + w;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:84:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__dynamic_call(h: a, w: b);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:94:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int area2ctrl_1__dynamic_fn({int w = 0, int h = 0}) {
  p('fixture.dart:102:5 area2ctrl_1__dynamic_fn');
  return h + w;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:107:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__dynamic_fn(h: a, w: b);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:116:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int area2ctrl_1__fn_apply({int w = 0, int h = 0}) {
  p('fixture.dart:124:5 area2ctrl_1__fn_apply');
  return h + w;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:129:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__fn_apply(h: a, w: b);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:138:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h__dynamic_call': flow_named_h__dynamic_call, 'flow_named_h__dynamic_fn': flow_named_h__dynamic_fn, 'flow_named_h__fn_apply': flow_named_h__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
