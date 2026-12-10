import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int mixflow_list_positional__dynamic_call(int x, {int q = -5}) {
  p('fixture.dart:11:5 mixflow_list_positional__dynamic_call');
  return x + q;
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__dynamic_call(a, q: b);
    sink(r);
  }
}

Future<void> flow_list_positional__dynamic_call() async {
  p('fixture.dart:27:14 flow_list_positional__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int mixflow_list_positional__dynamic_fn(int x, {int q = -5}) {
  p('fixture.dart:34:5 mixflow_list_positional__dynamic_fn');
  return x + q;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:14 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__dynamic_fn(a, q: b);
  sink(r);
}

Future<void> flow_list_positional__dynamic_fn() async {
  p('fixture.dart:48:14 flow_list_positional__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int mixflow_list_positional__fn_apply(int x, {int q = -5}) {
  p('fixture.dart:55:5 mixflow_list_positional__fn_apply');
  return x + q;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:60:14 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__fn_apply(a, q: b);
  sink(r);
}

Future<void> flow_list_positional__fn_apply() async {
  p('fixture.dart:69:14 flow_list_positional__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int mixctrl_1__dynamic_call(int x, {int q = -5}) {
  p('fixture.dart:75:5 mixctrl_1__dynamic_call');
  return x + q;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:81:16 CtxDynC.m');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__dynamic_call(a, q: b);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:91:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int mixctrl_1__dynamic_fn(int x, {int q = -5}) {
  p('fixture.dart:98:5 mixctrl_1__dynamic_fn');
  return x + q;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:103:14 ctxDynFnC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__dynamic_fn(a, q: b);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:112:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int mixctrl_1__fn_apply(int x, {int q = -5}) {
  p('fixture.dart:119:5 mixctrl_1__fn_apply');
  return x + q;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxApplyC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__fn_apply(a, q: b);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:133:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String mixflow_list_positional_string__dynamic_call(String x, {String q = "mark"}) {
  p('fixture.dart:139:8 mixflow_list_positional_string__dynamic_call');
  return x + q;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:145:16 CtxDynSE.m');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r = mixflow_list_positional_string__dynamic_call(a, q: b);
    sinkString(r);
  }
}

Future<void> flow_list_positional_string__dynamic_call() async {
  p('fixture.dart:155:14 flow_list_positional_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String mixflow_list_positional_string__dynamic_fn(String x, {String q = "mark"}) {
  p('fixture.dart:162:8 mixflow_list_positional_string__dynamic_fn');
  return x + q;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:167:14 ctxDynFnSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__dynamic_fn(a, q: b);
  sinkString(r);
}

Future<void> flow_list_positional_string__dynamic_fn() async {
  p('fixture.dart:176:14 flow_list_positional_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String mixflow_list_positional_string__fn_apply(String x, {String q = "mark"}) {
  p('fixture.dart:183:8 mixflow_list_positional_string__fn_apply');
  return x + q;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:188:14 ctxApplySE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__fn_apply(a, q: b);
  sinkString(r);
}

Future<void> flow_list_positional_string__fn_apply() async {
  p('fixture.dart:197:14 flow_list_positional_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String mixctrl_2__dynamic_call(String x, {String q = "mark"}) {
  p('fixture.dart:203:8 mixctrl_2__dynamic_call');
  return x + q;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:209:16 CtxDynSC.m');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r = mixctrl_2__dynamic_call(a, q: b);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:219:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String mixctrl_2__dynamic_fn(String x, {String q = "mark"}) {
  p('fixture.dart:226:8 mixctrl_2__dynamic_fn');
  return x + q;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:231:14 ctxDynFnSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__dynamic_fn(a, q: b);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:240:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String mixctrl_2__fn_apply(String x, {String q = "mark"}) {
  p('fixture.dart:247:8 mixctrl_2__fn_apply');
  return x + q;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:252:14 ctxApplySC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__fn_apply(a, q: b);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:261:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional__dynamic_call': flow_list_positional__dynamic_call, 'flow_list_positional__dynamic_fn': flow_list_positional__dynamic_fn, 'flow_list_positional__fn_apply': flow_list_positional__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_list_positional_string__dynamic_call': flow_list_positional_string__dynamic_call, 'flow_list_positional_string__dynamic_fn': flow_list_positional_string__dynamic_fn, 'flow_list_positional_string__fn_apply': flow_list_positional_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
