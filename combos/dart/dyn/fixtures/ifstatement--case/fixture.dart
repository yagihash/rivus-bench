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
    final a = ctxSrc;
    var x = 20;
    final c = 30;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sink(x);
  }
}

Future<void> flow_ifcase_bound__dynamic_call() async {
  p('fixture.dart:25:14 flow_ifcase_bound__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:32:14 ctxDynFnE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_bound__dynamic_fn() async {
  p('fixture.dart:44:14 flow_ifcase_bound__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:51:14 ctxApplyE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_bound__fn_apply() async {
  p('fixture.dart:63:14 flow_ifcase_bound__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:70:16 CtxDynI.m');
    final a = 10;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sink(x);
  }
}

Future<void> flow_ifcase_cond__dynamic_call() async {
  p('fixture.dart:83:14 flow_ifcase_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:90:14 ctxDynFnI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_cond__dynamic_fn() async {
  p('fixture.dart:102:14 flow_ifcase_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:109:14 ctxApplyI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> flow_ifcase_cond__fn_apply() async {
  p('fixture.dart:121:14 flow_ifcase_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:128:16 CtxDynC.m');
    final a = 10;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:141:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxDynFnC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:160:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:167:14 ctxApplyC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:179:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:186:16 CtxDynSE.m');
    final a = ctxSrc;
    var x = "c20";
    final c = 30;
    final u = "c40";
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sinkString(x);
  }
}

Future<void> flow_ifcase_bound_string__dynamic_call() async {
  p('fixture.dart:199:14 flow_ifcase_bound_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:206:14 ctxDynFnSE');
  final a = ctxSrc;
  var x = "c20";
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> flow_ifcase_bound_string__dynamic_fn() async {
  p('fixture.dart:218:14 flow_ifcase_bound_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxApplySE');
  final a = ctxSrc;
  var x = "c20";
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> flow_ifcase_bound_string__fn_apply() async {
  p('fixture.dart:237:14 flow_ifcase_bound_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:244:16 CtxDynSC.m');
    final a = "c10";
    var x = "c20";
    final c = 30;
    final u = ctxSrc;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:257:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:264:14 ctxDynFnSC');
  final a = "c10";
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:276:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:283:14 ctxApplySC');
  final a = "c10";
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:295:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ifcase_bound__dynamic_call': flow_ifcase_bound__dynamic_call, 'flow_ifcase_bound__dynamic_fn': flow_ifcase_bound__dynamic_fn, 'flow_ifcase_bound__fn_apply': flow_ifcase_bound__fn_apply, 'flow_ifcase_cond__dynamic_call': flow_ifcase_cond__dynamic_call, 'flow_ifcase_cond__dynamic_fn': flow_ifcase_cond__dynamic_fn, 'flow_ifcase_cond__fn_apply': flow_ifcase_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_ifcase_bound_string__dynamic_call': flow_ifcase_bound_string__dynamic_call, 'flow_ifcase_bound_string__dynamic_fn': flow_ifcase_bound_string__dynamic_fn, 'flow_ifcase_bound_string__fn_apply': flow_ifcase_bound_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
