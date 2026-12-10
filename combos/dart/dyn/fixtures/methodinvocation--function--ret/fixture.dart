import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int idfnflow_fn_arg_result__dynamic_call(int a) {
  p('fixture.dart:11:5 idfnflow_fn_arg_result__dynamic_call');
  return a;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__dynamic_call(a);
    return r;
  }
}

Future<void> flow_fn_arg_result__dynamic_call() async {
  p('fixture.dart:26:14 flow_fn_arg_result__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int idfnflow_fn_arg_result__dynamic_fn(int a) {
  p('fixture.dart:34:5 idfnflow_fn_arg_result__dynamic_fn');
  return a;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:13 ctxDynFnE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__dynamic_fn(a);
  return r;
}

Future<void> flow_fn_arg_result__dynamic_fn() async {
  p('fixture.dart:47:14 flow_fn_arg_result__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int idfnflow_fn_arg_result__fn_apply(int a) {
  p('fixture.dart:55:5 idfnflow_fn_arg_result__fn_apply');
  return a;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:60:13 ctxApplyE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__fn_apply(a);
  return r;
}

Future<void> flow_fn_arg_result__fn_apply() async {
  p('fixture.dart:68:14 flow_fn_arg_result__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

int idfnctrl_1__dynamic_call(int a) {
  p('fixture.dart:75:5 idfnctrl_1__dynamic_call');
  return a;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:81:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__dynamic_call(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:90:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int idfnctrl_1__dynamic_fn(int a) {
  p('fixture.dart:98:5 idfnctrl_1__dynamic_fn');
  return a;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:103:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__dynamic_fn(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int idfnctrl_1__fn_apply(int a) {
  p('fixture.dart:119:5 idfnctrl_1__fn_apply');
  return a;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__fn_apply(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:132:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__dynamic_call': flow_fn_arg_result__dynamic_call, 'flow_fn_arg_result__dynamic_fn': flow_fn_arg_result__dynamic_fn, 'flow_fn_arg_result__fn_apply': flow_fn_arg_result__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
