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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:27:15 CtxDynE.m');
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
    return x;
  }
}

Future<void> flow_frt_thrown__dynamic_call() async {
  p('fixture.dart:45:14 flow_frt_thrown__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int gflow_frt_thrown__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:53:5 gflow_frt_thrown__dynamic_fn');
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

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:68:13 ctxDynFnE');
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
  return x;
}

Future<void> flow_frt_thrown__dynamic_fn() async {
  p('fixture.dart:85:14 flow_frt_thrown__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int gflow_frt_thrown__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:93:5 gflow_frt_thrown__fn_apply');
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

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:108:13 ctxApplyE');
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
  return x;
}

Future<void> flow_frt_thrown__fn_apply() async {
  p('fixture.dart:125:14 flow_frt_thrown__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

int gflow_frt_cond__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:132:5 gflow_frt_cond__dynamic_call');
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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:148:15 CtxDynI.m');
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
    return x;
  }
}

Future<void> flow_frt_cond__dynamic_call() async {
  p('fixture.dart:166:14 flow_frt_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int gflow_frt_cond__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:174:5 gflow_frt_cond__dynamic_fn');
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

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:189:13 ctxDynFnI');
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
  return x;
}

Future<void> flow_frt_cond__dynamic_fn() async {
  p('fixture.dart:206:14 flow_frt_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int gflow_frt_cond__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:214:5 gflow_frt_cond__fn_apply');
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

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:229:13 ctxApplyI');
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
  return x;
}

Future<void> flow_frt_cond__fn_apply() async {
  p('fixture.dart:246:14 flow_frt_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

int gctrl_1__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:253:5 gctrl_1__dynamic_call');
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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:269:15 CtxDynC.m');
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
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:287:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int gctrl_1__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:295:5 gctrl_1__dynamic_fn');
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

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:310:13 ctxDynFnC');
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
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:327:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int gctrl_1__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:335:5 gctrl_1__fn_apply');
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

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:350:13 ctxApplyC');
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
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:367:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown__dynamic_call': flow_frt_thrown__dynamic_call, 'flow_frt_thrown__dynamic_fn': flow_frt_thrown__dynamic_fn, 'flow_frt_thrown__fn_apply': flow_frt_thrown__fn_apply, 'flow_frt_cond__dynamic_call': flow_frt_cond__dynamic_call, 'flow_frt_cond__dynamic_fn': flow_frt_cond__dynamic_fn, 'flow_frt_cond__fn_apply': flow_frt_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
