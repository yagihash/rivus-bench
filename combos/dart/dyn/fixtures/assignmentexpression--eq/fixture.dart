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
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    sink(x);
  }
}

Future<void> flow_eq_right__dynamic_call() async {
  p('fixture.dart:23:14 flow_eq_right__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:30:14 ctxDynFnE');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  sink(x);
}

Future<void> flow_eq_right__dynamic_fn() async {
  p('fixture.dart:40:14 flow_eq_right__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:47:14 ctxApplyE');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  sink(x);
}

Future<void> flow_eq_right__fn_apply() async {
  p('fixture.dart:57:14 flow_eq_right__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:64:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:75:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:82:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:92:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:99:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:109:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:116:16 CtxDynSE.m');
    final u = "c30";
    final a = "c10";
    final b = ctxSrc;
    var x = a;
    x = b;
    sinkString(x);
  }
}

Future<void> flow_eq_right_string__dynamic_call() async {
  p('fixture.dart:127:14 flow_eq_right_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:134:14 ctxDynFnSE');
  final u = "c30";
  final a = "c10";
  final b = ctxSrc;
  var x = a;
  x = b;
  sinkString(x);
}

Future<void> flow_eq_right_string__dynamic_fn() async {
  p('fixture.dart:144:14 flow_eq_right_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:151:14 ctxApplySE');
  final u = "c30";
  final a = "c10";
  final b = ctxSrc;
  var x = a;
  x = b;
  sinkString(x);
}

Future<void> flow_eq_right_string__fn_apply() async {
  p('fixture.dart:161:14 flow_eq_right_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:168:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    var x = a;
    x = b;
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:179:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:186:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  var x = a;
  x = b;
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:196:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:203:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  var x = a;
  x = b;
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:213:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_eq_right__dynamic_call': flow_eq_right__dynamic_call, 'flow_eq_right__dynamic_fn': flow_eq_right__dynamic_fn, 'flow_eq_right__fn_apply': flow_eq_right__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_eq_right_string__dynamic_call': flow_eq_right_string__dynamic_call, 'flow_eq_right_string__dynamic_fn': flow_eq_right_string__dynamic_fn, 'flow_eq_right_string__fn_apply': flow_eq_right_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
