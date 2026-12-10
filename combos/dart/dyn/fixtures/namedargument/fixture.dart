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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = area2flow_named_h__dynamic_call(h: a, w: b);
    sink(r);
  }
}

Future<void> flow_named_h__dynamic_call() async {
  p('fixture.dart:27:14 flow_named_h__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int area2flow_named_h__dynamic_fn({int w = 0, int h = 0}) {
  p('fixture.dart:34:5 area2flow_named_h__dynamic_fn');
  return h + w;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:14 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__dynamic_fn(h: a, w: b);
  sink(r);
}

Future<void> flow_named_h__dynamic_fn() async {
  p('fixture.dart:48:14 flow_named_h__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int area2flow_named_h__fn_apply({int w = 0, int h = 0}) {
  p('fixture.dart:55:5 area2flow_named_h__fn_apply');
  return h + w;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:60:14 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__fn_apply(h: a, w: b);
  sink(r);
}

Future<void> flow_named_h__fn_apply() async {
  p('fixture.dart:69:14 flow_named_h__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int area2ctrl_1__dynamic_call({int w = 0, int h = 0}) {
  p('fixture.dart:75:5 area2ctrl_1__dynamic_call');
  return h + w;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:81:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = area2ctrl_1__dynamic_call(h: a, w: b);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:91:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int area2ctrl_1__dynamic_fn({int w = 0, int h = 0}) {
  p('fixture.dart:98:5 area2ctrl_1__dynamic_fn');
  return h + w;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:103:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__dynamic_fn(h: a, w: b);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:112:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int area2ctrl_1__fn_apply({int w = 0, int h = 0}) {
  p('fixture.dart:119:5 area2ctrl_1__fn_apply');
  return h + w;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__fn_apply(h: a, w: b);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:133:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String area2flow_named_h_string__dynamic_call({String w = "", String h = ""}) {
  p('fixture.dart:139:8 area2flow_named_h_string__dynamic_call');
  return h + w;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:145:16 CtxDynSE.m');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final r = area2flow_named_h_string__dynamic_call(h: a, w: b);
    sinkString(r);
  }
}

Future<void> flow_named_h_string__dynamic_call() async {
  p('fixture.dart:155:14 flow_named_h_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String area2flow_named_h_string__dynamic_fn({String w = "", String h = ""}) {
  p('fixture.dart:162:8 area2flow_named_h_string__dynamic_fn');
  return h + w;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:167:14 ctxDynFnSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = area2flow_named_h_string__dynamic_fn(h: a, w: b);
  sinkString(r);
}

Future<void> flow_named_h_string__dynamic_fn() async {
  p('fixture.dart:176:14 flow_named_h_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String area2flow_named_h_string__fn_apply({String w = "", String h = ""}) {
  p('fixture.dart:183:8 area2flow_named_h_string__fn_apply');
  return h + w;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:188:14 ctxApplySE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = area2flow_named_h_string__fn_apply(h: a, w: b);
  sinkString(r);
}

Future<void> flow_named_h_string__fn_apply() async {
  p('fixture.dart:197:14 flow_named_h_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String area2ctrl_2__dynamic_call({String w = "", String h = ""}) {
  p('fixture.dart:203:8 area2ctrl_2__dynamic_call');
  return h + w;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:209:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final r = area2ctrl_2__dynamic_call(h: a, w: b);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:219:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String area2ctrl_2__dynamic_fn({String w = "", String h = ""}) {
  p('fixture.dart:226:8 area2ctrl_2__dynamic_fn');
  return h + w;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:231:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2__dynamic_fn(h: a, w: b);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:240:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String area2ctrl_2__fn_apply({String w = "", String h = ""}) {
  p('fixture.dart:247:8 area2ctrl_2__fn_apply');
  return h + w;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:252:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2__fn_apply(h: a, w: b);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:261:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_h__dynamic_call': flow_named_h__dynamic_call, 'flow_named_h__dynamic_fn': flow_named_h__dynamic_fn, 'flow_named_h__fn_apply': flow_named_h__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_named_h_string__dynamic_call': flow_named_h_string__dynamic_call, 'flow_named_h_string__dynamic_fn': flow_named_h_string__dynamic_fn, 'flow_named_h_string__fn_apply': flow_named_h_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
