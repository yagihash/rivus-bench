import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg__dynamic_call {
  int m(int a) {
    p('fixture.dart:12:7 Fxflow_null_aware_arg__dynamic_call.m');
    return a;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:19:16 CtxDynE.m');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__dynamic_call();
    final Fxflow_null_aware_arg__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

Future<void> flow_null_aware_arg__dynamic_call() async {
  p('fixture.dart:31:14 flow_null_aware_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fxflow_null_aware_arg__dynamic_fn {
  int m(int a) {
    p('fixture.dart:39:7 Fxflow_null_aware_arg__dynamic_fn.m');
    return a;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxDynFnE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__dynamic_fn();
  final Fxflow_null_aware_arg__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_arg__dynamic_fn() async {
  p('fixture.dart:56:14 flow_null_aware_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fxflow_null_aware_arg__fn_apply {
  int m(int a) {
    p('fixture.dart:64:7 Fxflow_null_aware_arg__fn_apply.m');
    return a;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxApplyE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__fn_apply();
  final Fxflow_null_aware_arg__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_arg__fn_apply() async {
  p('fixture.dart:81:14 flow_null_aware_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Fxflow_null_aware_cond__dynamic_call {
  int m(int a) {
    p('fixture.dart:88:7 Fxflow_null_aware_cond__dynamic_call.m');
    return a;
  }
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:95:16 CtxDynI.m');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__dynamic_call();
    final Fxflow_null_aware_cond__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

Future<void> flow_null_aware_cond__dynamic_call() async {
  p('fixture.dart:107:14 flow_null_aware_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

class Fxflow_null_aware_cond__dynamic_fn {
  int m(int a) {
    p('fixture.dart:115:7 Fxflow_null_aware_cond__dynamic_fn.m');
    return a;
  }
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:121:14 ctxDynFnI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__dynamic_fn();
  final Fxflow_null_aware_cond__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__dynamic_fn() async {
  p('fixture.dart:132:14 flow_null_aware_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

class Fxflow_null_aware_cond__fn_apply {
  int m(int a) {
    p('fixture.dart:140:7 Fxflow_null_aware_cond__fn_apply.m');
    return a;
  }
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:146:14 ctxApplyI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__fn_apply();
  final Fxflow_null_aware_cond__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__fn_apply() async {
  p('fixture.dart:157:14 flow_null_aware_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class Fxctrl_1__dynamic_call {
  int m(int a) {
    p('fixture.dart:164:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:171:16 CtxDynC.m');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__dynamic_call();
    final Fxctrl_1__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:183:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Fxctrl_1__dynamic_fn {
  int m(int a) {
    p('fixture.dart:191:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:197:14 ctxDynFnC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__dynamic_fn();
  final Fxctrl_1__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:208:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Fxctrl_1__fn_apply {
  int m(int a) {
    p('fixture.dart:216:7 Fxctrl_1__fn_apply.m');
    return a;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:222:14 ctxApplyC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__fn_apply();
  final Fxctrl_1__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:233:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fxflow_null_aware_arg_string__dynamic_call {
  String m(String a) {
    p('fixture.dart:240:10 Fxflow_null_aware_arg_string__dynamic_call.m');
    return a;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:247:16 CtxDynSE.m');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__dynamic_call();
    final Fxflow_null_aware_arg_string__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  }
}

Future<void> flow_null_aware_arg_string__dynamic_call() async {
  p('fixture.dart:259:14 flow_null_aware_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fxflow_null_aware_arg_string__dynamic_fn {
  String m(String a) {
    p('fixture.dart:267:10 Fxflow_null_aware_arg_string__dynamic_fn.m');
    return a;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:273:14 ctxDynFnSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__dynamic_fn();
  final Fxflow_null_aware_arg_string__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> flow_null_aware_arg_string__dynamic_fn() async {
  p('fixture.dart:284:14 flow_null_aware_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fxflow_null_aware_arg_string__fn_apply {
  String m(String a) {
    p('fixture.dart:292:10 Fxflow_null_aware_arg_string__fn_apply.m');
    return a;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:298:14 ctxApplySE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__fn_apply();
  final Fxflow_null_aware_arg_string__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> flow_null_aware_arg_string__fn_apply() async {
  p('fixture.dart:309:14 flow_null_aware_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fxctrl_2__dynamic_call {
  String m(String a) {
    p('fixture.dart:316:10 Fxctrl_2__dynamic_call.m');
    return a;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:323:16 CtxDynSC.m');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__dynamic_call();
    final Fxctrl_2__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:335:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Fxctrl_2__dynamic_fn {
  String m(String a) {
    p('fixture.dart:343:10 Fxctrl_2__dynamic_fn.m');
    return a;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:349:14 ctxDynFnSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__dynamic_fn();
  final Fxctrl_2__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:360:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Fxctrl_2__fn_apply {
  String m(String a) {
    p('fixture.dart:368:10 Fxctrl_2__fn_apply.m');
    return a;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:374:14 ctxApplySC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__fn_apply();
  final Fxctrl_2__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:385:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__dynamic_call': flow_null_aware_arg__dynamic_call, 'flow_null_aware_arg__dynamic_fn': flow_null_aware_arg__dynamic_fn, 'flow_null_aware_arg__fn_apply': flow_null_aware_arg__fn_apply, 'flow_null_aware_cond__dynamic_call': flow_null_aware_cond__dynamic_call, 'flow_null_aware_cond__dynamic_fn': flow_null_aware_cond__dynamic_fn, 'flow_null_aware_cond__fn_apply': flow_null_aware_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_null_aware_arg_string__dynamic_call': flow_null_aware_arg_string__dynamic_call, 'flow_null_aware_arg_string__dynamic_fn': flow_null_aware_arg_string__dynamic_fn, 'flow_null_aware_arg_string__fn_apply': flow_null_aware_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
