import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_arrow_body_result__dynamic_call(int v) => v; // @p 55-56 fixture.dart:11:5 giveflow_arrow_body_result__dynamic_call

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:14:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__dynamic_call(a);
    sink(r);
  }
}

Future<void> flow_arrow_body_result__dynamic_call() async {
  p('fixture.dart:23:14 flow_arrow_body_result__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int giveflow_arrow_body_result__dynamic_fn(int v) => v; // @p 53-54 fixture.dart:30:5 giveflow_arrow_body_result__dynamic_fn

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:32:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__dynamic_fn(a);
  sink(r);
}

Future<void> flow_arrow_body_result__dynamic_fn() async {
  p('fixture.dart:40:14 flow_arrow_body_result__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int giveflow_arrow_body_result__fn_apply(int v) => v; // @p 51-52 fixture.dart:47:5 giveflow_arrow_body_result__fn_apply

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:49:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__fn_apply(a);
  sink(r);
}

Future<void> flow_arrow_body_result__fn_apply() async {
  p('fixture.dart:57:14 flow_arrow_body_result__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int givectrl_1__dynamic_call(int v) => v; // @p 39-40 fixture.dart:63:5 givectrl_1__dynamic_call

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:66:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__dynamic_call(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:75:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int givectrl_1__dynamic_fn(int v) => v; // @p 37-38 fixture.dart:82:5 givectrl_1__dynamic_fn

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:84:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__dynamic_fn(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:92:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int givectrl_1__fn_apply(int v) => v; // @p 35-36 fixture.dart:99:5 givectrl_1__fn_apply

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:101:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__fn_apply(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:109:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String giveflow_arrow_body_result_string__dynamic_call(String v) => v; // @p 68-69 fixture.dart:115:8 giveflow_arrow_body_result_string__dynamic_call

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:118:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = giveflow_arrow_body_result_string__dynamic_call(a);
    sinkString(r);
  }
}

Future<void> flow_arrow_body_result_string__dynamic_call() async {
  p('fixture.dart:127:14 flow_arrow_body_result_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String giveflow_arrow_body_result_string__dynamic_fn(String v) => v; // @p 66-67 fixture.dart:134:8 giveflow_arrow_body_result_string__dynamic_fn

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:136:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__dynamic_fn(a);
  sinkString(r);
}

Future<void> flow_arrow_body_result_string__dynamic_fn() async {
  p('fixture.dart:144:14 flow_arrow_body_result_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String giveflow_arrow_body_result_string__fn_apply(String v) => v; // @p 64-65 fixture.dart:151:8 giveflow_arrow_body_result_string__fn_apply

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:153:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__fn_apply(a);
  sinkString(r);
}

Future<void> flow_arrow_body_result_string__fn_apply() async {
  p('fixture.dart:161:14 flow_arrow_body_result_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String givectrl_2__dynamic_call(String v) => v; // @p 45-46 fixture.dart:167:8 givectrl_2__dynamic_call

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:170:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = givectrl_2__dynamic_call(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:179:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String givectrl_2__dynamic_fn(String v) => v; // @p 43-44 fixture.dart:186:8 givectrl_2__dynamic_fn

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:188:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__dynamic_fn(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:196:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String givectrl_2__fn_apply(String v) => v; // @p 41-42 fixture.dart:203:8 givectrl_2__fn_apply

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:205:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__fn_apply(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:213:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_arrow_body_result__dynamic_call': flow_arrow_body_result__dynamic_call, 'flow_arrow_body_result__dynamic_fn': flow_arrow_body_result__dynamic_fn, 'flow_arrow_body_result__fn_apply': flow_arrow_body_result__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_arrow_body_result_string__dynamic_call': flow_arrow_body_result_string__dynamic_call, 'flow_arrow_body_result_string__dynamic_fn': flow_arrow_body_result_string__dynamic_fn, 'flow_arrow_body_result_string__fn_apply': flow_arrow_body_result_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
