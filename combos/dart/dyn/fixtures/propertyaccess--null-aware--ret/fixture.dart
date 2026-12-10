import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_null_aware_field__dynamic_call {
  final int _v;
  Gxflow_null_aware_field__dynamic_call(this._v);
  int get v {
    p('fixture.dart:14:11 Gxflow_null_aware_field__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:18:11 Gxflow_null_aware_field__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:25:15 CtxDynE.m');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__dynamic_call(a);
    final Gxflow_null_aware_field__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

Future<void> flow_null_aware_field__dynamic_call() async {
  p('fixture.dart:37:14 flow_null_aware_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_field__dynamic_fn {
  final int _v;
  Gxflow_null_aware_field__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:48:11 Gxflow_null_aware_field__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:52:11 Gxflow_null_aware_field__dynamic_fn.w');
    return _v + _v;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:58:13 ctxDynFnE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__dynamic_fn(a);
  final Gxflow_null_aware_field__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_field__dynamic_fn() async {
  p('fixture.dart:69:14 flow_null_aware_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_field__fn_apply {
  final int _v;
  Gxflow_null_aware_field__fn_apply(this._v);
  int get v {
    p('fixture.dart:80:11 Gxflow_null_aware_field__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:84:11 Gxflow_null_aware_field__fn_apply.w');
    return _v + _v;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:90:13 ctxApplyE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__fn_apply(a);
  final Gxflow_null_aware_field__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_field__fn_apply() async {
  p('fixture.dart:101:14 flow_null_aware_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Gxflow_null_aware_cond__dynamic_call {
  final int _v;
  Gxflow_null_aware_cond__dynamic_call(this._v);
  int get v {
    p('fixture.dart:111:11 Gxflow_null_aware_cond__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:115:11 Gxflow_null_aware_cond__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:122:15 CtxDynI.m');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__dynamic_call(a);
    final Gxflow_null_aware_cond__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

Future<void> flow_null_aware_cond__dynamic_call() async {
  p('fixture.dart:134:14 flow_null_aware_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_cond__dynamic_fn {
  final int _v;
  Gxflow_null_aware_cond__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:145:11 Gxflow_null_aware_cond__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:149:11 Gxflow_null_aware_cond__dynamic_fn.w');
    return _v + _v;
  }
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:155:13 ctxDynFnI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__dynamic_fn(a);
  final Gxflow_null_aware_cond__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_cond__dynamic_fn() async {
  p('fixture.dart:166:14 flow_null_aware_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_cond__fn_apply {
  final int _v;
  Gxflow_null_aware_cond__fn_apply(this._v);
  int get v {
    p('fixture.dart:177:11 Gxflow_null_aware_cond__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:181:11 Gxflow_null_aware_cond__fn_apply.w');
    return _v + _v;
  }
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:187:13 ctxApplyI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__fn_apply(a);
  final Gxflow_null_aware_cond__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> flow_null_aware_cond__fn_apply() async {
  p('fixture.dart:198:14 flow_null_aware_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class Gxctrl_1__dynamic_call {
  final int _v;
  Gxctrl_1__dynamic_call(this._v);
  int get v {
    p('fixture.dart:208:11 Gxctrl_1__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:212:11 Gxctrl_1__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:219:15 CtxDynC.m');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__dynamic_call(a);
    final Gxctrl_1__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:231:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Gxctrl_1__dynamic_fn {
  final int _v;
  Gxctrl_1__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:242:11 Gxctrl_1__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:246:11 Gxctrl_1__dynamic_fn.w');
    return _v + _v;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:252:13 ctxDynFnC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__dynamic_fn(a);
  final Gxctrl_1__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:263:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Gxctrl_1__fn_apply {
  final int _v;
  Gxctrl_1__fn_apply(this._v);
  int get v {
    p('fixture.dart:274:11 Gxctrl_1__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:278:11 Gxctrl_1__fn_apply.w');
    return _v + _v;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:284:13 ctxApplyC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__fn_apply(a);
  final Gxctrl_1__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:295:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__dynamic_call': flow_null_aware_field__dynamic_call, 'flow_null_aware_field__dynamic_fn': flow_null_aware_field__dynamic_fn, 'flow_null_aware_field__fn_apply': flow_null_aware_field__fn_apply, 'flow_null_aware_cond__dynamic_call': flow_null_aware_cond__dynamic_call, 'flow_null_aware_cond__dynamic_fn': flow_null_aware_cond__dynamic_fn, 'flow_null_aware_cond__fn_apply': flow_null_aware_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
