import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_arrow_body_result__dynamic_call(int v) => v; // @p 55-56 fixture.dart:11:5 giveflow_arrow_body_result__dynamic_call

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:14:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__dynamic_call(a);
    return r;
  }
}

Future<void> flow_arrow_body_result__dynamic_call() async {
  p('fixture.dart:23:14 flow_arrow_body_result__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int giveflow_arrow_body_result__dynamic_fn(int v) => v; // @p 53-54 fixture.dart:31:5 giveflow_arrow_body_result__dynamic_fn

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:33:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__dynamic_fn(a);
  return r;
}

Future<void> flow_arrow_body_result__dynamic_fn() async {
  p('fixture.dart:41:14 flow_arrow_body_result__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int giveflow_arrow_body_result__fn_apply(int v) => v; // @p 51-52 fixture.dart:49:5 giveflow_arrow_body_result__fn_apply

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:51:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__fn_apply(a);
  return r;
}

Future<void> flow_arrow_body_result__fn_apply() async {
  p('fixture.dart:59:14 flow_arrow_body_result__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

int givectrl_1__dynamic_call(int v) => v; // @p 39-40 fixture.dart:66:5 givectrl_1__dynamic_call

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:69:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__dynamic_call(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:78:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int givectrl_1__dynamic_fn(int v) => v; // @p 37-38 fixture.dart:86:5 givectrl_1__dynamic_fn

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:88:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__dynamic_fn(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:96:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int givectrl_1__fn_apply(int v) => v; // @p 35-36 fixture.dart:104:5 givectrl_1__fn_apply

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:106:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__fn_apply(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:114:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_arrow_body_result__dynamic_call': flow_arrow_body_result__dynamic_call, 'flow_arrow_body_result__dynamic_fn': flow_arrow_body_result__dynamic_fn, 'flow_arrow_body_result__fn_apply': flow_arrow_body_result__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
