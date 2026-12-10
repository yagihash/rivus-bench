import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:12:16 CtxDynE.m');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

Future<void> flow_case_bind__dynamic_call() async {
  p('fixture.dart:23:14 flow_case_bind__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:30:14 ctxDynFnE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

Future<void> flow_case_bind__dynamic_fn() async {
  p('fixture.dart:40:14 flow_case_bind__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:47:14 ctxApplyE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

Future<void> flow_case_bind__fn_apply() async {
  p('fixture.dart:57:14 flow_case_bind__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:64:16 CtxDynI.m');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

Future<void> flow_case_test__dynamic_call() async {
  p('fixture.dart:75:14 flow_case_test__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:82:14 ctxDynFnI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

Future<void> flow_case_test__dynamic_fn() async {
  p('fixture.dart:92:14 flow_case_test__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:99:14 ctxApplyI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

Future<void> flow_case_test__fn_apply() async {
  p('fixture.dart:109:14 flow_case_test__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:116:16 CtxDynC.m');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:127:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:134:14 ctxDynFnC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:144:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:151:14 ctxApplyC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:161:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:168:16 CtxDynSE.m');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = ["", if (o case String v when v != "") v];
    sinkString(l.last);
  }
}

Future<void> flow_case_bind_string__dynamic_call() async {
  p('fixture.dart:179:14 flow_case_bind_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:186:14 ctxDynFnSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

Future<void> flow_case_bind_string__dynamic_fn() async {
  p('fixture.dart:196:14 flow_case_bind_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:203:14 ctxApplySE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

Future<void> flow_case_bind_string__fn_apply() async {
  p('fixture.dart:213:14 flow_case_bind_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:220:16 CtxDynSC.m');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = ["", if (o case String v when v != "") v];
    sinkString(l.last);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:231:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:238:14 ctxDynFnSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:248:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:255:14 ctxApplySC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:265:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_case_bind__dynamic_call': flow_case_bind__dynamic_call, 'flow_case_bind__dynamic_fn': flow_case_bind__dynamic_fn, 'flow_case_bind__fn_apply': flow_case_bind__fn_apply, 'flow_case_test__dynamic_call': flow_case_test__dynamic_call, 'flow_case_test__dynamic_fn': flow_case_test__dynamic_fn, 'flow_case_test__fn_apply': flow_case_test__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_case_bind_string__dynamic_call': flow_case_bind_string__dynamic_call, 'flow_case_bind_string__dynamic_fn': flow_case_bind_string__dynamic_fn, 'flow_case_bind_string__fn_apply': flow_case_bind_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
