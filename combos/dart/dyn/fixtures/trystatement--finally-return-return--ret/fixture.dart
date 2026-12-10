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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:27:15 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__dynamic_call(a, b, e, c);
    return r;
  }
}

Future<void> flow_frr_try__dynamic_call() async {
  p('fixture.dart:39:14 flow_frr_try__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int gflow_frr_try__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:47:5 gflow_frr_try__dynamic_fn');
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

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__dynamic_fn(a, b, e, c);
  return r;
}

Future<void> flow_frr_try__dynamic_fn() async {
  p('fixture.dart:73:14 flow_frr_try__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int gflow_frr_try__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:81:5 gflow_frr_try__fn_apply');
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

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:96:13 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__fn_apply(a, b, e, c);
  return r;
}

Future<void> flow_frr_try__fn_apply() async {
  p('fixture.dart:107:14 flow_frr_try__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

int gflow_frr_cond__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:114:5 gflow_frr_cond__dynamic_call');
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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:130:15 CtxDynI.m');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__dynamic_call(a, b, e, c);
    return r;
  }
}

Future<void> flow_frr_cond__dynamic_call() async {
  p('fixture.dart:142:14 flow_frr_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int gflow_frr_cond__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:150:5 gflow_frr_cond__dynamic_fn');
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

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:165:13 ctxDynFnI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__dynamic_fn(a, b, e, c);
  return r;
}

Future<void> flow_frr_cond__dynamic_fn() async {
  p('fixture.dart:176:14 flow_frr_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int gflow_frr_cond__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:184:5 gflow_frr_cond__fn_apply');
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

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:199:13 ctxApplyI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__fn_apply(a, b, e, c);
  return r;
}

Future<void> flow_frr_cond__fn_apply() async {
  p('fixture.dart:210:14 flow_frr_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

int gctrl_1__dynamic_call(int a, int b, int e, int c) {
  p('fixture.dart:217:5 gctrl_1__dynamic_call');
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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:233:15 CtxDynC.m');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__dynamic_call(a, b, e, c);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:245:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int gctrl_1__dynamic_fn(int a, int b, int e, int c) {
  p('fixture.dart:253:5 gctrl_1__dynamic_fn');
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

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:268:13 ctxDynFnC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__dynamic_fn(a, b, e, c);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:279:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int gctrl_1__fn_apply(int a, int b, int e, int c) {
  p('fixture.dart:287:5 gctrl_1__fn_apply');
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

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:302:13 ctxApplyC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__fn_apply(a, b, e, c);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:313:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try__dynamic_call': flow_frr_try__dynamic_call, 'flow_frr_try__dynamic_fn': flow_frr_try__dynamic_fn, 'flow_frr_try__fn_apply': flow_frr_try__fn_apply, 'flow_frr_cond__dynamic_call': flow_frr_cond__dynamic_call, 'flow_frr_cond__dynamic_fn': flow_frr_cond__dynamic_fn, 'flow_frr_cond__fn_apply': flow_frr_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
