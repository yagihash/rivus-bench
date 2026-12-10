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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__dynamic_call(a);
    final r2 = growflow_default_kept_arg__dynamic_call(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

Future<void> flow_default_kept_arg__dynamic_call() async {
  p('fixture.dart:29:14 flow_default_kept_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int growflow_default_kept_arg__dynamic_fn(int x, [int y = -5]) {
  p('fixture.dart:36:5 growflow_default_kept_arg__dynamic_fn');
  return x + y;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:41:14 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__dynamic_fn(a);
  final r2 = growflow_default_kept_arg__dynamic_fn(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> flow_default_kept_arg__dynamic_fn() async {
  p('fixture.dart:52:14 flow_default_kept_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int growflow_default_kept_arg__fn_apply(int x, [int y = -5]) {
  p('fixture.dart:59:5 growflow_default_kept_arg__fn_apply');
  return x + y;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:64:14 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__fn_apply(a);
  final r2 = growflow_default_kept_arg__fn_apply(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> flow_default_kept_arg__fn_apply() async {
  p('fixture.dart:75:14 flow_default_kept_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int growctrl_1__dynamic_call(int x, [int y = -5]) {
  p('fixture.dart:81:5 growctrl_1__dynamic_call');
  return x + y;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:87:16 CtxDynC.m');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__dynamic_call(a);
    final r2 = growctrl_1__dynamic_call(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:99:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int growctrl_1__dynamic_fn(int x, [int y = -5]) {
  p('fixture.dart:106:5 growctrl_1__dynamic_fn');
  return x + y;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:111:14 ctxDynFnC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__dynamic_fn(a);
  final r2 = growctrl_1__dynamic_fn(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int growctrl_1__fn_apply(int x, [int y = -5]) {
  p('fixture.dart:129:5 growctrl_1__fn_apply');
  return x + y;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:134:14 ctxApplyC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__fn_apply(a);
  final r2 = growctrl_1__fn_apply(-5, b);
  final r = r1 + r2;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:145:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String growflow_default_kept_arg_string__dynamic_call(String x, [String y = "mark"]) {
  p('fixture.dart:151:8 growflow_default_kept_arg_string__dynamic_call');
  return x + y;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:157:16 CtxDynSE.m');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r1 = growflow_default_kept_arg_string__dynamic_call(a);
    final r2 = growflow_default_kept_arg_string__dynamic_call("mark", b);
    final r = r1 + r2;
    sinkString(r);
  }
}

Future<void> flow_default_kept_arg_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_default_kept_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String growflow_default_kept_arg_string__dynamic_fn(String x, [String y = "mark"]) {
  p('fixture.dart:176:8 growflow_default_kept_arg_string__dynamic_fn');
  return x + y;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:181:14 ctxDynFnSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__dynamic_fn(a);
  final r2 = growflow_default_kept_arg_string__dynamic_fn("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> flow_default_kept_arg_string__dynamic_fn() async {
  p('fixture.dart:192:14 flow_default_kept_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String growflow_default_kept_arg_string__fn_apply(String x, [String y = "mark"]) {
  p('fixture.dart:199:8 growflow_default_kept_arg_string__fn_apply');
  return x + y;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:204:14 ctxApplySE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__fn_apply(a);
  final r2 = growflow_default_kept_arg_string__fn_apply("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> flow_default_kept_arg_string__fn_apply() async {
  p('fixture.dart:215:14 flow_default_kept_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String growctrl_2__dynamic_call(String x, [String y = "mark"]) {
  p('fixture.dart:221:8 growctrl_2__dynamic_call');
  return x + y;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:227:16 CtxDynSC.m');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r1 = growctrl_2__dynamic_call(a);
    final r2 = growctrl_2__dynamic_call("mark", b);
    final r = r1 + r2;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String growctrl_2__dynamic_fn(String x, [String y = "mark"]) {
  p('fixture.dart:246:8 growctrl_2__dynamic_fn');
  return x + y;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:251:14 ctxDynFnSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__dynamic_fn(a);
  final r2 = growctrl_2__dynamic_fn("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:262:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String growctrl_2__fn_apply(String x, [String y = "mark"]) {
  p('fixture.dart:269:8 growctrl_2__fn_apply');
  return x + y;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:274:14 ctxApplySC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__fn_apply(a);
  final r2 = growctrl_2__fn_apply("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:285:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg__dynamic_call': flow_default_kept_arg__dynamic_call, 'flow_default_kept_arg__dynamic_fn': flow_default_kept_arg__dynamic_fn, 'flow_default_kept_arg__fn_apply': flow_default_kept_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_default_kept_arg_string__dynamic_call': flow_default_kept_arg_string__dynamic_call, 'flow_default_kept_arg_string__dynamic_fn': flow_default_kept_arg_string__dynamic_fn, 'flow_default_kept_arg_string__fn_apply': flow_default_kept_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
