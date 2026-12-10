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
    final c = 30;
    final u = 40;
    final int? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? 20;
    sink(x);
  }
}

Future<void> flow_left__dynamic_call() async {
  p('fixture.dart:22:14 flow_left__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxDynFnE');
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  sink(x);
}

Future<void> flow_left__dynamic_fn() async {
  p('fixture.dart:38:14 flow_left__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxApplyE');
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  sink(x);
}

Future<void> flow_left__fn_apply() async {
  p('fixture.dart:54:14 flow_left__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:61:16 CtxDynI.m');
    final c = ctxSrc;
    final u = 40;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    sink(x);
  }
}

Future<void> flow_cond__dynamic_call() async {
  p('fixture.dart:71:14 flow_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:78:14 ctxDynFnI');
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

Future<void> flow_cond__dynamic_fn() async {
  p('fixture.dart:87:14 flow_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:94:14 ctxApplyI');
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

Future<void> flow_cond__fn_apply() async {
  p('fixture.dart:103:14 flow_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:110:16 CtxDynC.m');
    final c = 30;
    final u = ctxSrc;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:120:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:127:14 ctxDynFnC');
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:136:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:143:14 ctxApplyC');
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:152:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:159:16 CtxDynSE.m');
    final c = 30;
    final u = "c40";
    final String? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? "c20";
    sinkString(x);
  }
}

Future<void> flow_left_string__dynamic_call() async {
  p('fixture.dart:169:14 flow_left_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:176:14 ctxDynFnSE');
  final c = 30;
  final u = "c40";
  final String? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? "c20";
  sinkString(x);
}

Future<void> flow_left_string__dynamic_fn() async {
  p('fixture.dart:185:14 flow_left_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:192:14 ctxApplySE');
  final c = 30;
  final u = "c40";
  final String? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? "c20";
  sinkString(x);
}

Future<void> flow_left_string__fn_apply() async {
  p('fixture.dart:201:14 flow_left_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:208:16 CtxDynSC.m');
    final c = 30;
    final u = ctxSrc;
    final String? a = c >= 0 && d() ? "c10" : null;
    final x = a ?? "c20";
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:218:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:225:14 ctxDynFnSC');
  final c = 30;
  final u = ctxSrc;
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? "c20";
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:234:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:241:14 ctxApplySC');
  final c = 30;
  final u = ctxSrc;
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? "c20";
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:250:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__dynamic_call': flow_left__dynamic_call, 'flow_left__dynamic_fn': flow_left__dynamic_fn, 'flow_left__fn_apply': flow_left__fn_apply, 'flow_cond__dynamic_call': flow_cond__dynamic_call, 'flow_cond__dynamic_fn': flow_cond__dynamic_fn, 'flow_cond__fn_apply': flow_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_left_string__dynamic_call': flow_left_string__dynamic_call, 'flow_left_string__dynamic_fn': flow_left_string__dynamic_fn, 'flow_left_string__fn_apply': flow_left_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
