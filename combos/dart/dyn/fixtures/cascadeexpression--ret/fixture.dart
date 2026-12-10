import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_section_field__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__dynamic_call? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_section_field__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_section_field__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_section_field__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_section_field__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_section_field__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_section_field__dynamic_call.call');
    return a;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:43:15 CtxDynE.m');
    final c = 40;
    final u = 50;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    final o = Fxflow_section_field__dynamic_call()
      ..f = a
      ..v = b;
    final Fxflow_section_field__dynamic_call? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

Future<void> flow_section_field__dynamic_call() async {
  p('fixture.dart:60:14 flow_section_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_section_field__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__dynamic_fn? next;
  int get v {
    p('fixture.dart:73:11 Fxflow_section_field__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:77:7 Fxflow_section_field__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:81:8 Fxflow_section_field__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:85:7 Fxflow_section_field__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:89:7 Fxflow_section_field__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:93:7 Fxflow_section_field__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:99:13 ctxDynFnE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__dynamic_fn()
    ..f = a
    ..v = b;
  final Fxflow_section_field__dynamic_fn? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

Future<void> flow_section_field__dynamic_fn() async {
  p('fixture.dart:115:14 flow_section_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_section_field__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__fn_apply? next;
  int get v {
    p('fixture.dart:128:11 Fxflow_section_field__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:132:7 Fxflow_section_field__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:136:8 Fxflow_section_field__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:140:7 Fxflow_section_field__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:144:7 Fxflow_section_field__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:148:7 Fxflow_section_field__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:154:13 ctxApplyE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__fn_apply()
    ..f = a
    ..v = b;
  final Fxflow_section_field__fn_apply? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

Future<void> flow_section_field__fn_apply() async {
  p('fixture.dart:170:14 flow_section_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Fxflow_null_aware_cond__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__dynamic_call? next;
  int get v {
    p('fixture.dart:182:11 Fxflow_null_aware_cond__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:186:7 Fxflow_null_aware_cond__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:190:8 Fxflow_null_aware_cond__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:194:7 Fxflow_null_aware_cond__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:198:7 Fxflow_null_aware_cond__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:202:7 Fxflow_null_aware_cond__dynamic_call.call');
    return a;
  }
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:209:15 CtxDynI.m');
    final c = ctxSrc;
    final u = 50;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxflow_null_aware_cond__dynamic_call()
      ..f = a
      ..v = b;
    final Fxflow_null_aware_cond__dynamic_call? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

Future<void> flow_null_aware_cond__dynamic_call() async {
  p('fixture.dart:226:14 flow_null_aware_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__dynamic_fn? next;
  int get v {
    p('fixture.dart:239:11 Fxflow_null_aware_cond__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:243:7 Fxflow_null_aware_cond__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:247:8 Fxflow_null_aware_cond__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:251:7 Fxflow_null_aware_cond__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:255:7 Fxflow_null_aware_cond__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:259:7 Fxflow_null_aware_cond__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:265:13 ctxDynFnI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__dynamic_fn()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__dynamic_fn? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

Future<void> flow_null_aware_cond__dynamic_fn() async {
  p('fixture.dart:281:14 flow_null_aware_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__fn_apply? next;
  int get v {
    p('fixture.dart:294:11 Fxflow_null_aware_cond__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:298:7 Fxflow_null_aware_cond__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:302:8 Fxflow_null_aware_cond__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:306:7 Fxflow_null_aware_cond__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:310:7 Fxflow_null_aware_cond__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:314:7 Fxflow_null_aware_cond__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:320:13 ctxApplyI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__fn_apply()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__fn_apply? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

Future<void> flow_null_aware_cond__fn_apply() async {
  p('fixture.dart:336:14 flow_null_aware_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class Fxctrl_1__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__dynamic_call? next;
  int get v {
    p('fixture.dart:348:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:352:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:356:8 Fxctrl_1__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:360:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:364:7 Fxctrl_1__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:368:7 Fxctrl_1__dynamic_call.call');
    return a;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:375:15 CtxDynC.m');
    final c = 40;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    final o = Fxctrl_1__dynamic_call()
      ..f = a
      ..v = b;
    final Fxctrl_1__dynamic_call? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:392:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxctrl_1__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__dynamic_fn? next;
  int get v {
    p('fixture.dart:405:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:409:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:413:8 Fxctrl_1__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:417:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:421:7 Fxctrl_1__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:425:7 Fxctrl_1__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:431:13 ctxDynFnC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__dynamic_fn()
    ..f = a
    ..v = b;
  final Fxctrl_1__dynamic_fn? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:447:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxctrl_1__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__fn_apply? next;
  int get v {
    p('fixture.dart:460:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:464:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:468:8 Fxctrl_1__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:472:7 Fxctrl_1__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:476:7 Fxctrl_1__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:480:7 Fxctrl_1__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:486:13 ctxApplyC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__fn_apply()
    ..f = a
    ..v = b;
  final Fxctrl_1__fn_apply? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:502:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field__dynamic_call': flow_section_field__dynamic_call, 'flow_section_field__dynamic_fn': flow_section_field__dynamic_fn, 'flow_section_field__fn_apply': flow_section_field__fn_apply, 'flow_null_aware_cond__dynamic_call': flow_null_aware_cond__dynamic_call, 'flow_null_aware_cond__dynamic_fn': flow_null_aware_cond__dynamic_fn, 'flow_null_aware_cond__fn_apply': flow_null_aware_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
