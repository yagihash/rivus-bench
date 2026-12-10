import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_method_arg__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__dynamic_call? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_method_arg__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_method_arg__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_method_arg__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_method_arg__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_method_arg__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_method_arg__dynamic_call.call');
    return a;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:43:15 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__dynamic_call();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

Future<void> flow_method_arg__dynamic_call() async {
  p('fixture.dart:55:14 flow_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_method_arg__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__dynamic_fn? next;
  int get v {
    p('fixture.dart:68:11 Fxflow_method_arg__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:72:7 Fxflow_method_arg__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:76:8 Fxflow_method_arg__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:80:7 Fxflow_method_arg__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:84:7 Fxflow_method_arg__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:88:7 Fxflow_method_arg__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:94:13 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__dynamic_fn();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> flow_method_arg__dynamic_fn() async {
  p('fixture.dart:105:14 flow_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_method_arg__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__fn_apply? next;
  int get v {
    p('fixture.dart:118:11 Fxflow_method_arg__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:122:7 Fxflow_method_arg__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:126:8 Fxflow_method_arg__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:130:7 Fxflow_method_arg__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:134:7 Fxflow_method_arg__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:138:7 Fxflow_method_arg__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:144:13 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__fn_apply();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> flow_method_arg__fn_apply() async {
  p('fixture.dart:155:14 flow_method_arg__fn_apply');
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
    p('fixture.dart:167:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:171:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:175:8 Fxctrl_1__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:179:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:183:7 Fxctrl_1__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:187:7 Fxctrl_1__dynamic_call.call');
    return a;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:194:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__dynamic_call();
    o.f = b;
    final r = o.addf(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:206:14 ctrl_1__dynamic_call');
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
    p('fixture.dart:219:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:223:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:227:8 Fxctrl_1__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:231:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:235:7 Fxctrl_1__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:239:7 Fxctrl_1__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:245:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__dynamic_fn();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:256:14 ctrl_1__dynamic_fn');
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
    p('fixture.dart:269:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:273:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:277:8 Fxctrl_1__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:281:7 Fxctrl_1__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:285:7 Fxctrl_1__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:289:7 Fxctrl_1__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:295:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__fn_apply();
  o.f = b;
  final r = o.addf(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:306:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__dynamic_call': flow_method_arg__dynamic_call, 'flow_method_arg__dynamic_fn': flow_method_arg__dynamic_fn, 'flow_method_arg__fn_apply': flow_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
