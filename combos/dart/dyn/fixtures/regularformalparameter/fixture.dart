import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int twiceflow_regular_arg_param__dynamic_call(x) {
  p('fixture.dart:11:5 twiceflow_regular_arg_param__dynamic_call');
  return x + x;
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:17:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__dynamic_call(a);
    sink(r);
  }
}

Future<void> flow_regular_arg_param__dynamic_call() async {
  p('fixture.dart:26:14 flow_regular_arg_param__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int twiceflow_regular_arg_param__dynamic_fn(x) {
  p('fixture.dart:33:5 twiceflow_regular_arg_param__dynamic_fn');
  return x + x;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__dynamic_fn(a);
  sink(r);
}

Future<void> flow_regular_arg_param__dynamic_fn() async {
  p('fixture.dart:46:14 flow_regular_arg_param__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int twiceflow_regular_arg_param__fn_apply(x) {
  p('fixture.dart:53:5 twiceflow_regular_arg_param__fn_apply');
  return x + x;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__fn_apply(a);
  sink(r);
}

Future<void> flow_regular_arg_param__fn_apply() async {
  p('fixture.dart:66:14 flow_regular_arg_param__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int twicectrl_1__dynamic_call(x) {
  p('fixture.dart:72:5 twicectrl_1__dynamic_call');
  return x + x;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:78:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__dynamic_call(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:87:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int twicectrl_1__dynamic_fn(x) {
  p('fixture.dart:94:5 twicectrl_1__dynamic_fn');
  return x + x;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:99:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__dynamic_fn(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:107:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int twicectrl_1__fn_apply(x) {
  p('fixture.dart:114:5 twicectrl_1__fn_apply');
  return x + x;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:119:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__fn_apply(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:127:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String twiceflow_regular_arg_param_string__dynamic_call(x) {
  p('fixture.dart:133:8 twiceflow_regular_arg_param_string__dynamic_call');
  return x + x;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:139:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = twiceflow_regular_arg_param_string__dynamic_call(a);
    sinkString(r);
  }
}

Future<void> flow_regular_arg_param_string__dynamic_call() async {
  p('fixture.dart:148:14 flow_regular_arg_param_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String twiceflow_regular_arg_param_string__dynamic_fn(x) {
  p('fixture.dart:155:8 twiceflow_regular_arg_param_string__dynamic_fn');
  return x + x;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:160:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__dynamic_fn(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__dynamic_fn() async {
  p('fixture.dart:168:14 flow_regular_arg_param_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String twiceflow_regular_arg_param_string__fn_apply(x) {
  p('fixture.dart:175:8 twiceflow_regular_arg_param_string__fn_apply');
  return x + x;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:180:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__fn_apply(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__fn_apply() async {
  p('fixture.dart:188:14 flow_regular_arg_param_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String twicectrl_2__dynamic_call(x) {
  p('fixture.dart:194:8 twicectrl_2__dynamic_call');
  return x + x;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:200:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = twicectrl_2__dynamic_call(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:209:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String twicectrl_2__dynamic_fn(x) {
  p('fixture.dart:216:8 twicectrl_2__dynamic_fn');
  return x + x;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:221:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__dynamic_fn(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:229:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String twicectrl_2__fn_apply(x) {
  p('fixture.dart:236:8 twicectrl_2__fn_apply');
  return x + x;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:241:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__fn_apply(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:249:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_regular_arg_param__dynamic_call': flow_regular_arg_param__dynamic_call, 'flow_regular_arg_param__dynamic_fn': flow_regular_arg_param__dynamic_fn, 'flow_regular_arg_param__fn_apply': flow_regular_arg_param__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_regular_arg_param_string__dynamic_call': flow_regular_arg_param_string__dynamic_call, 'flow_regular_arg_param_string__dynamic_fn': flow_regular_arg_param_string__dynamic_fn, 'flow_regular_arg_param_string__fn_apply': flow_regular_arg_param_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
