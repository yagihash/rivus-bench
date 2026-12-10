import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int sum2flow_first__dynamic_call(int a, int b) {
  p('fixture.dart:11:5 sum2flow_first__dynamic_call');
  return a + b;
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__dynamic_call(a, b);
    sink(r);
  }
}

Future<void> flow_first__dynamic_call() async {
  p('fixture.dart:27:14 flow_first__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int sum2flow_first__dynamic_fn(int a, int b) {
  p('fixture.dart:34:5 sum2flow_first__dynamic_fn');
  return a + b;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:14 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__dynamic_fn(a, b);
  sink(r);
}

Future<void> flow_first__dynamic_fn() async {
  p('fixture.dart:48:14 flow_first__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int sum2flow_first__fn_apply(int a, int b) {
  p('fixture.dart:55:5 sum2flow_first__fn_apply');
  return a + b;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:60:14 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__fn_apply(a, b);
  sink(r);
}

Future<void> flow_first__fn_apply() async {
  p('fixture.dart:69:14 flow_first__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int sum2ctrl_1__dynamic_call(int a, int b) {
  p('fixture.dart:75:5 sum2ctrl_1__dynamic_call');
  return a + b;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:81:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__dynamic_call(a, b);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:91:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int sum2ctrl_1__dynamic_fn(int a, int b) {
  p('fixture.dart:98:5 sum2ctrl_1__dynamic_fn');
  return a + b;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:103:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__dynamic_fn(a, b);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:112:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int sum2ctrl_1__fn_apply(int a, int b) {
  p('fixture.dart:119:5 sum2ctrl_1__fn_apply');
  return a + b;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__fn_apply(a, b);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:133:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String sum2flow_first_string__dynamic_call(String a, String b) {
  p('fixture.dart:139:8 sum2flow_first_string__dynamic_call');
  return a + b;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:145:16 CtxDynSE.m');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final r = sum2flow_first_string__dynamic_call(a, b);
    sinkString(r);
  }
}

Future<void> flow_first_string__dynamic_call() async {
  p('fixture.dart:155:14 flow_first_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String sum2flow_first_string__dynamic_fn(String a, String b) {
  p('fixture.dart:162:8 sum2flow_first_string__dynamic_fn');
  return a + b;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:167:14 ctxDynFnSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__dynamic_fn(a, b);
  sinkString(r);
}

Future<void> flow_first_string__dynamic_fn() async {
  p('fixture.dart:176:14 flow_first_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String sum2flow_first_string__fn_apply(String a, String b) {
  p('fixture.dart:183:8 sum2flow_first_string__fn_apply');
  return a + b;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:188:14 ctxApplySE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__fn_apply(a, b);
  sinkString(r);
}

Future<void> flow_first_string__fn_apply() async {
  p('fixture.dart:197:14 flow_first_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String sum2ctrl_2__dynamic_call(String a, String b) {
  p('fixture.dart:203:8 sum2ctrl_2__dynamic_call');
  return a + b;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:209:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final r = sum2ctrl_2__dynamic_call(a, b);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:219:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String sum2ctrl_2__dynamic_fn(String a, String b) {
  p('fixture.dart:226:8 sum2ctrl_2__dynamic_fn');
  return a + b;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:231:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__dynamic_fn(a, b);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:240:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String sum2ctrl_2__fn_apply(String a, String b) {
  p('fixture.dart:247:8 sum2ctrl_2__fn_apply');
  return a + b;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:252:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__fn_apply(a, b);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:261:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_first__dynamic_call': flow_first__dynamic_call, 'flow_first__dynamic_fn': flow_first__dynamic_fn, 'flow_first__fn_apply': flow_first__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_first_string__dynamic_call': flow_first_string__dynamic_call, 'flow_first_string__dynamic_fn': flow_first_string__dynamic_fn, 'flow_first_string__fn_apply': flow_first_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
