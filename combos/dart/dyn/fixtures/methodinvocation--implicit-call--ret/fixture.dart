import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_implicit_call_arg_result__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__dynamic_call? next;
  int get v {
    p('fixture.dart:16:11 Fxflow_implicit_call_arg_result__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:20:7 Fxflow_implicit_call_arg_result__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:24:8 Fxflow_implicit_call_arg_result__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:28:7 Fxflow_implicit_call_arg_result__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:32:7 Fxflow_implicit_call_arg_result__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:36:7 Fxflow_implicit_call_arg_result__dynamic_call.call');
    return a;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:43:15 CtxDynE.m');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__dynamic_call();
    final r = o(a);
    return r;
  }
}

Future<void> flow_implicit_call_arg_result__dynamic_call() async {
  p('fixture.dart:53:14 flow_implicit_call_arg_result__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__dynamic_fn? next;
  int get v {
    p('fixture.dart:66:11 Fxflow_implicit_call_arg_result__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:70:7 Fxflow_implicit_call_arg_result__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:74:8 Fxflow_implicit_call_arg_result__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:78:7 Fxflow_implicit_call_arg_result__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:82:7 Fxflow_implicit_call_arg_result__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:86:7 Fxflow_implicit_call_arg_result__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:92:13 ctxDynFnE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__dynamic_fn();
  final r = o(a);
  return r;
}

Future<void> flow_implicit_call_arg_result__dynamic_fn() async {
  p('fixture.dart:101:14 flow_implicit_call_arg_result__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__fn_apply? next;
  int get v {
    p('fixture.dart:114:11 Fxflow_implicit_call_arg_result__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:118:7 Fxflow_implicit_call_arg_result__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:122:8 Fxflow_implicit_call_arg_result__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:126:7 Fxflow_implicit_call_arg_result__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:130:7 Fxflow_implicit_call_arg_result__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:134:7 Fxflow_implicit_call_arg_result__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:140:13 ctxApplyE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__fn_apply();
  final r = o(a);
  return r;
}

Future<void> flow_implicit_call_arg_result__fn_apply() async {
  p('fixture.dart:149:14 flow_implicit_call_arg_result__fn_apply');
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
    p('fixture.dart:161:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:165:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:169:8 Fxctrl_1__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:173:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:177:7 Fxctrl_1__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:181:7 Fxctrl_1__dynamic_call.call');
    return a;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:188:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__dynamic_call();
    final r = o(a);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:198:14 ctrl_1__dynamic_call');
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
    p('fixture.dart:211:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:215:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:219:8 Fxctrl_1__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:223:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:227:7 Fxctrl_1__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:231:7 Fxctrl_1__dynamic_fn.call');
    return a;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:237:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__dynamic_fn();
  final r = o(a);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:246:14 ctrl_1__dynamic_fn');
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
    p('fixture.dart:259:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:263:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:267:8 Fxctrl_1__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:271:7 Fxctrl_1__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:275:7 Fxctrl_1__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:279:7 Fxctrl_1__fn_apply.call');
    return a;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:285:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__fn_apply();
  final r = o(a);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:294:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__dynamic_call': flow_implicit_call_arg_result__dynamic_call, 'flow_implicit_call_arg_result__dynamic_fn': flow_implicit_call_arg_result__dynamic_fn, 'flow_implicit_call_arg_result__fn_apply': flow_implicit_call_arg_result__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
