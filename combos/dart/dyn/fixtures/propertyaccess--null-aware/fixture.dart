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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:25:16 CtxDynE.m');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__dynamic_call(a);
    final Gxflow_null_aware_field__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

Future<void> flow_null_aware_field__dynamic_call() async {
  p('fixture.dart:37:14 flow_null_aware_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Gxflow_null_aware_field__dynamic_fn {
  final int _v;
  Gxflow_null_aware_field__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:47:11 Gxflow_null_aware_field__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:51:11 Gxflow_null_aware_field__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxDynFnE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__dynamic_fn(a);
  final Gxflow_null_aware_field__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_field__dynamic_fn() async {
  p('fixture.dart:68:14 flow_null_aware_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Gxflow_null_aware_field__fn_apply {
  final int _v;
  Gxflow_null_aware_field__fn_apply(this._v);
  int get v {
    p('fixture.dart:78:11 Gxflow_null_aware_field__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:82:11 Gxflow_null_aware_field__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:88:14 ctxApplyE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__fn_apply(a);
  final Gxflow_null_aware_field__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_field__fn_apply() async {
  p('fixture.dart:99:14 flow_null_aware_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Gxflow_null_aware_cond__dynamic_call {
  final int _v;
  Gxflow_null_aware_cond__dynamic_call(this._v);
  int get v {
    p('fixture.dart:108:11 Gxflow_null_aware_cond__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:112:11 Gxflow_null_aware_cond__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:119:16 CtxDynI.m');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__dynamic_call(a);
    final Gxflow_null_aware_cond__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

Future<void> flow_null_aware_cond__dynamic_call() async {
  p('fixture.dart:131:14 flow_null_aware_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

class Gxflow_null_aware_cond__dynamic_fn {
  final int _v;
  Gxflow_null_aware_cond__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:141:11 Gxflow_null_aware_cond__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:145:11 Gxflow_null_aware_cond__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:151:14 ctxDynFnI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__dynamic_fn(a);
  final Gxflow_null_aware_cond__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__dynamic_fn() async {
  p('fixture.dart:162:14 flow_null_aware_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

class Gxflow_null_aware_cond__fn_apply {
  final int _v;
  Gxflow_null_aware_cond__fn_apply(this._v);
  int get v {
    p('fixture.dart:172:11 Gxflow_null_aware_cond__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:176:11 Gxflow_null_aware_cond__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:182:14 ctxApplyI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__fn_apply(a);
  final Gxflow_null_aware_cond__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> flow_null_aware_cond__fn_apply() async {
  p('fixture.dart:193:14 flow_null_aware_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class Gxctrl_1__dynamic_call {
  final int _v;
  Gxctrl_1__dynamic_call(this._v);
  int get v {
    p('fixture.dart:202:11 Gxctrl_1__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:206:11 Gxctrl_1__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:213:16 CtxDynC.m');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__dynamic_call(a);
    final Gxctrl_1__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:225:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Gxctrl_1__dynamic_fn {
  final int _v;
  Gxctrl_1__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:235:11 Gxctrl_1__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:239:11 Gxctrl_1__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:245:14 ctxDynFnC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__dynamic_fn(a);
  final Gxctrl_1__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:256:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Gxctrl_1__fn_apply {
  final int _v;
  Gxctrl_1__fn_apply(this._v);
  int get v {
    p('fixture.dart:266:11 Gxctrl_1__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:270:11 Gxctrl_1__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:276:14 ctxApplyC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__fn_apply(a);
  final Gxctrl_1__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:287:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Gxflow_null_aware_field_string__dynamic_call {
  final String _v;
  Gxflow_null_aware_field_string__dynamic_call(this._v);
  String get v {
    p('fixture.dart:296:14 Gxflow_null_aware_field_string__dynamic_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:300:14 Gxflow_null_aware_field_string__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:307:16 CtxDynSE.m');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__dynamic_call(a);
    final Gxflow_null_aware_field_string__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  }
}

Future<void> flow_null_aware_field_string__dynamic_call() async {
  p('fixture.dart:319:14 flow_null_aware_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Gxflow_null_aware_field_string__dynamic_fn {
  final String _v;
  Gxflow_null_aware_field_string__dynamic_fn(this._v);
  String get v {
    p('fixture.dart:329:14 Gxflow_null_aware_field_string__dynamic_fn.v');
    return _v;
  }
  String get w {
    p('fixture.dart:333:14 Gxflow_null_aware_field_string__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:339:14 ctxDynFnSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__dynamic_fn(a);
  final Gxflow_null_aware_field_string__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__dynamic_fn() async {
  p('fixture.dart:350:14 flow_null_aware_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Gxflow_null_aware_field_string__fn_apply {
  final String _v;
  Gxflow_null_aware_field_string__fn_apply(this._v);
  String get v {
    p('fixture.dart:360:14 Gxflow_null_aware_field_string__fn_apply.v');
    return _v;
  }
  String get w {
    p('fixture.dart:364:14 Gxflow_null_aware_field_string__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:370:14 ctxApplySE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__fn_apply(a);
  final Gxflow_null_aware_field_string__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> flow_null_aware_field_string__fn_apply() async {
  p('fixture.dart:381:14 flow_null_aware_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Gxctrl_2__dynamic_call {
  final String _v;
  Gxctrl_2__dynamic_call(this._v);
  String get v {
    p('fixture.dart:390:14 Gxctrl_2__dynamic_call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:394:14 Gxctrl_2__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:401:16 CtxDynSC.m');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__dynamic_call(a);
    final Gxctrl_2__dynamic_call? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:413:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Gxctrl_2__dynamic_fn {
  final String _v;
  Gxctrl_2__dynamic_fn(this._v);
  String get v {
    p('fixture.dart:423:14 Gxctrl_2__dynamic_fn.v');
    return _v;
  }
  String get w {
    p('fixture.dart:427:14 Gxctrl_2__dynamic_fn.w');
    return _v + _v;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:433:14 ctxDynFnSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__dynamic_fn(a);
  final Gxctrl_2__dynamic_fn? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:444:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Gxctrl_2__fn_apply {
  final String _v;
  Gxctrl_2__fn_apply(this._v);
  String get v {
    p('fixture.dart:454:14 Gxctrl_2__fn_apply.v');
    return _v;
  }
  String get w {
    p('fixture.dart:458:14 Gxctrl_2__fn_apply.w');
    return _v + _v;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:464:14 ctxApplySC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__fn_apply(a);
  final Gxctrl_2__fn_apply? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:475:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__dynamic_call': flow_null_aware_field__dynamic_call, 'flow_null_aware_field__dynamic_fn': flow_null_aware_field__dynamic_fn, 'flow_null_aware_field__fn_apply': flow_null_aware_field__fn_apply, 'flow_null_aware_cond__dynamic_call': flow_null_aware_cond__dynamic_call, 'flow_null_aware_cond__dynamic_fn': flow_null_aware_cond__dynamic_fn, 'flow_null_aware_cond__fn_apply': flow_null_aware_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_null_aware_field_string__dynamic_call': flow_null_aware_field_string__dynamic_call, 'flow_null_aware_field_string__dynamic_fn': flow_null_aware_field_string__dynamic_fn, 'flow_null_aware_field_string__fn_apply': flow_null_aware_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
