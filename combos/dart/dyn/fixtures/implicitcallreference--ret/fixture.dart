import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_call_through_ref__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__dynamic_call? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_call_through_ref__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_call_through_ref__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_call_through_ref__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_call_through_ref__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_call_through_ref__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_call_through_ref__dynamic_call.call');
    return a;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:43:15 CtxDynE.m');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__dynamic_call();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  }
}

Future<void> flow_call_through_ref__dynamic_call() async {
  p('fixture.dart:54:14 flow_call_through_ref__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_call_through_ref__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__dynamic_fn? next;
  int get v {
    p('fixture.dart:67:11 Fxflow_call_through_ref__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:71:7 Fxflow_call_through_ref__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:75:8 Fxflow_call_through_ref__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:79:7 Fxflow_call_through_ref__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:83:7 Fxflow_call_through_ref__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:87:7 Fxflow_call_through_ref__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:93:13 ctxDynFnE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__dynamic_fn();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

Future<void> flow_call_through_ref__dynamic_fn() async {
  p('fixture.dart:103:14 flow_call_through_ref__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_call_through_ref__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__fn_apply? next;
  int get v {
    p('fixture.dart:116:11 Fxflow_call_through_ref__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:120:7 Fxflow_call_through_ref__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:124:8 Fxflow_call_through_ref__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:128:7 Fxflow_call_through_ref__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:132:7 Fxflow_call_through_ref__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:136:7 Fxflow_call_through_ref__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:142:13 ctxApplyE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__fn_apply();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

Future<void> flow_call_through_ref__fn_apply() async {
  p('fixture.dart:152:14 flow_call_through_ref__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Fxctrl_1__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__dynamic_call? next;
  int get v {
    p('fixture.dart:164:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:168:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:172:8 Fxctrl_1__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:176:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:180:7 Fxctrl_1__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:184:7 Fxctrl_1__dynamic_call.call');
    return a;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:191:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__dynamic_call();
    final int Function(int) f = o;
    final r = f(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:202:14 ctrl_1__dynamic_call');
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
    p('fixture.dart:215:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:219:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:223:8 Fxctrl_1__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:227:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:231:7 Fxctrl_1__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:235:7 Fxctrl_1__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:241:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__dynamic_fn();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:251:14 ctrl_1__dynamic_fn');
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
    p('fixture.dart:264:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:268:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:272:8 Fxctrl_1__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:276:7 Fxctrl_1__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:280:7 Fxctrl_1__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:284:7 Fxctrl_1__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:290:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__fn_apply();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:300:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_call_through_ref__dynamic_call': flow_call_through_ref__dynamic_call, 'flow_call_through_ref__dynamic_fn': flow_call_through_ref__dynamic_fn, 'flow_call_through_ref__fn_apply': flow_call_through_ref__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
