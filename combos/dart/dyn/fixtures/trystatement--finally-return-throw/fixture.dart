import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frt_thrown__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:11:5 gflow_frt_thrown__dynamic_call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__dynamic_call(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

Future<void> flow_frt_thrown__dynamic_call() async {
  p('fixture.dart:45:14 flow_frt_thrown__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

int gflow_frt_thrown__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:52:5 gflow_frt_thrown__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:67:14 ctxDynFnE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__dynamic_fn(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_thrown__dynamic_fn() async {
  p('fixture.dart:84:14 flow_frt_thrown__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

int gflow_frt_thrown__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:91:5 gflow_frt_thrown__fn_apply');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:106:14 ctxApplyE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__fn_apply(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_thrown__fn_apply() async {
  p('fixture.dart:123:14 flow_frt_thrown__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

int gflow_frt_cond__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:129:5 gflow_frt_cond__dynamic_call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:145:16 CtxDynI.m');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__dynamic_call(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

Future<void> flow_frt_cond__dynamic_call() async {
  p('fixture.dart:163:14 flow_frt_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

int gflow_frt_cond__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:170:5 gflow_frt_cond__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:185:14 ctxDynFnI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__dynamic_fn(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_cond__dynamic_fn() async {
  p('fixture.dart:202:14 flow_frt_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

int gflow_frt_cond__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:209:5 gflow_frt_cond__fn_apply');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:224:14 ctxApplyI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__fn_apply(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> flow_frt_cond__fn_apply() async {
  p('fixture.dart:241:14 flow_frt_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

int gctrl_1__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:247:5 gctrl_1__dynamic_call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:263:16 CtxDynC.m');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__dynamic_call(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:281:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

int gctrl_1__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:288:5 gctrl_1__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:303:14 ctxDynFnC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__dynamic_fn(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:320:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

int gctrl_1__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:327:5 gctrl_1__fn_apply');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:342:14 ctxApplyC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__fn_apply(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:359:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

String gflow_frt_thrown_string__dynamic_call(String a, String b, String e, int c) {
  p('fixture.dart:365:8 gflow_frt_thrown_string__dynamic_call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:381:16 CtxDynSE.m');
    var x = "";
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    try {
      final r = gflow_frt_thrown_string__dynamic_call(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  }
}

Future<void> flow_frt_thrown_string__dynamic_call() async {
  p('fixture.dart:399:14 flow_frt_thrown_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

String gflow_frt_thrown_string__dynamic_fn(String a, String b, String e, int c) {
  p('fixture.dart:406:8 gflow_frt_thrown_string__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:421:14 ctxDynFnSE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__dynamic_fn(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> flow_frt_thrown_string__dynamic_fn() async {
  p('fixture.dart:438:14 flow_frt_thrown_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

String gflow_frt_thrown_string__fn_apply(String a, String b, String e, int c) {
  p('fixture.dart:445:8 gflow_frt_thrown_string__fn_apply');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:460:14 ctxApplySE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__fn_apply(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> flow_frt_thrown_string__fn_apply() async {
  p('fixture.dart:477:14 flow_frt_thrown_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

String gctrl_2__dynamic_call(String a, String b, String e, int c) {
  p('fixture.dart:483:8 gctrl_2__dynamic_call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:499:16 CtxDynSC.m');
    var x = "";
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_2__dynamic_call(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:517:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

String gctrl_2__dynamic_fn(String a, String b, String e, int c) {
  p('fixture.dart:524:8 gctrl_2__dynamic_fn');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:539:14 ctxDynFnSC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__dynamic_fn(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:556:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

String gctrl_2__fn_apply(String a, String b, String e, int c) {
  p('fixture.dart:563:8 gctrl_2__fn_apply');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:578:14 ctxApplySC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__fn_apply(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:595:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown__dynamic_call': flow_frt_thrown__dynamic_call, 'flow_frt_thrown__dynamic_fn': flow_frt_thrown__dynamic_fn, 'flow_frt_thrown__fn_apply': flow_frt_thrown__fn_apply, 'flow_frt_cond__dynamic_call': flow_frt_cond__dynamic_call, 'flow_frt_cond__dynamic_fn': flow_frt_cond__dynamic_fn, 'flow_frt_cond__fn_apply': flow_frt_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_frt_thrown_string__dynamic_call': flow_frt_thrown_string__dynamic_call, 'flow_frt_thrown_string__dynamic_fn': flow_frt_thrown_string__dynamic_fn, 'flow_frt_thrown_string__fn_apply': flow_frt_thrown_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
