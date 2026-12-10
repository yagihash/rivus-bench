import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_setter_arg__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__dynamic_call? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_setter_arg__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_setter_arg__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_setter_arg__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_setter_arg__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_setter_arg__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_setter_arg__dynamic_call.call');
    return a;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:43:15 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__dynamic_call();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  }
}

Future<void> flow_setter_arg__dynamic_call() async {
  p('fixture.dart:56:14 flow_setter_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_setter_arg__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__dynamic_fn? next;
  int get v {
    p('fixture.dart:69:11 Fxflow_setter_arg__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:73:7 Fxflow_setter_arg__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:77:8 Fxflow_setter_arg__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:81:7 Fxflow_setter_arg__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:85:7 Fxflow_setter_arg__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:89:7 Fxflow_setter_arg__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:95:13 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__dynamic_fn();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> flow_setter_arg__dynamic_fn() async {
  p('fixture.dart:107:14 flow_setter_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_setter_arg__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__fn_apply? next;
  int get v {
    p('fixture.dart:120:11 Fxflow_setter_arg__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:124:7 Fxflow_setter_arg__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:128:8 Fxflow_setter_arg__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:132:7 Fxflow_setter_arg__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:136:7 Fxflow_setter_arg__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:140:7 Fxflow_setter_arg__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:146:13 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__fn_apply();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> flow_setter_arg__fn_apply() async {
  p('fixture.dart:158:14 flow_setter_arg__fn_apply');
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
    p('fixture.dart:170:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:174:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:178:8 Fxctrl_1__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:182:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:186:7 Fxctrl_1__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:190:7 Fxctrl_1__dynamic_call.call');
    return a;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:197:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__dynamic_call();
    o.v = a;
    o.v += b;
    final r = o.v;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:210:14 ctrl_1__dynamic_call');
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
    p('fixture.dart:223:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:227:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:231:8 Fxctrl_1__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:235:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:239:7 Fxctrl_1__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:243:7 Fxctrl_1__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:249:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__dynamic_fn();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:261:14 ctrl_1__dynamic_fn');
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
    p('fixture.dart:274:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:278:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:282:8 Fxctrl_1__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:286:7 Fxctrl_1__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:290:7 Fxctrl_1__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:294:7 Fxctrl_1__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:300:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__fn_apply();
  o.v = a;
  o.v += b;
  final r = o.v;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:312:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__dynamic_call': flow_setter_arg__dynamic_call, 'flow_setter_arg__dynamic_fn': flow_setter_arg__dynamic_fn, 'flow_setter_arg__fn_apply': flow_setter_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
