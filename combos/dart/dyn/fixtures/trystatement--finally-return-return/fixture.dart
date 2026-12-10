import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frr_try__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:11:5 gflow_frr_try__dynamic_call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:27:16 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__dynamic_call(a, b, e, c);
    sink(r);
  }
}

Future<void> flow_frr_try__dynamic_call() async {
  p('fixture.dart:39:14 flow_frr_try__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int gflow_frr_try__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:46:5 gflow_frr_try__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__dynamic_fn(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_try__dynamic_fn() async {
  p('fixture.dart:72:14 flow_frr_try__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int gflow_frr_try__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:79:5 gflow_frr_try__fn_apply');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:94:14 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__fn_apply(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_try__fn_apply() async {
  p('fixture.dart:105:14 flow_frr_try__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int gflow_frr_cond__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:111:5 gflow_frr_cond__dynamic_call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:127:16 CtxDynI.m');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__dynamic_call(a, b, e, c);
    sink(r);
  }
}

Future<void> flow_frr_cond__dynamic_call() async {
  p('fixture.dart:139:14 flow_frr_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

int gflow_frr_cond__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:146:5 gflow_frr_cond__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:161:14 ctxDynFnI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__dynamic_fn(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_cond__dynamic_fn() async {
  p('fixture.dart:172:14 flow_frr_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

int gflow_frr_cond__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:179:5 gflow_frr_cond__fn_apply');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:194:14 ctxApplyI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__fn_apply(a, b, e, c);
  sink(r);
}

Future<void> flow_frr_cond__fn_apply() async {
  p('fixture.dart:205:14 flow_frr_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

int gctrl_1__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:211:5 gctrl_1__dynamic_call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:227:16 CtxDynC.m');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__dynamic_call(a, b, e, c);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:239:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int gctrl_1__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:246:5 gctrl_1__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:261:14 ctxDynFnC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__dynamic_fn(a, b, e, c);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:272:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int gctrl_1__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:279:5 gctrl_1__fn_apply');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:294:14 ctxApplyC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__fn_apply(a, b, e, c);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:305:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String gflow_frr_try_string__dynamic_call(String a, String b, String e, int c) {
  p('fixture.dart:311:8 gflow_frr_try_string__dynamic_call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:327:16 CtxDynSE.m');
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    final r = gflow_frr_try_string__dynamic_call(a, b, e, c);
    sinkString(r);
  }
}

Future<void> flow_frr_try_string__dynamic_call() async {
  p('fixture.dart:339:14 flow_frr_try_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String gflow_frr_try_string__dynamic_fn(String a, String b, String e, int c) {
  p('fixture.dart:346:8 gflow_frr_try_string__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:361:14 ctxDynFnSE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__dynamic_fn(a, b, e, c);
  sinkString(r);
}

Future<void> flow_frr_try_string__dynamic_fn() async {
  p('fixture.dart:372:14 flow_frr_try_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String gflow_frr_try_string__fn_apply(String a, String b, String e, int c) {
  p('fixture.dart:379:8 gflow_frr_try_string__fn_apply');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:394:14 ctxApplySE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__fn_apply(a, b, e, c);
  sinkString(r);
}

Future<void> flow_frr_try_string__fn_apply() async {
  p('fixture.dart:405:14 flow_frr_try_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String gctrl_2__dynamic_call(String a, String b, String e, int c) {
  p('fixture.dart:411:8 gctrl_2__dynamic_call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:427:16 CtxDynSC.m');
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_2__dynamic_call(a, b, e, c);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:439:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String gctrl_2__dynamic_fn(String a, String b, String e, int c) {
  p('fixture.dart:446:8 gctrl_2__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:461:14 ctxDynFnSC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__dynamic_fn(a, b, e, c);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:472:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String gctrl_2__fn_apply(String a, String b, String e, int c) {
  p('fixture.dart:479:8 gctrl_2__fn_apply');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:494:14 ctxApplySC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__fn_apply(a, b, e, c);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:505:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try__dynamic_call': flow_frr_try__dynamic_call, 'flow_frr_try__dynamic_fn': flow_frr_try__dynamic_fn, 'flow_frr_try__fn_apply': flow_frr_try__fn_apply, 'flow_frr_cond__dynamic_call': flow_frr_cond__dynamic_call, 'flow_frr_cond__dynamic_fn': flow_frr_cond__dynamic_fn, 'flow_frr_cond__fn_apply': flow_frr_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_frr_try_string__dynamic_call': flow_frr_try_string__dynamic_call, 'flow_frr_try_string__dynamic_fn': flow_frr_try_string__dynamic_fn, 'flow_frr_try_string__fn_apply': flow_frr_try_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
