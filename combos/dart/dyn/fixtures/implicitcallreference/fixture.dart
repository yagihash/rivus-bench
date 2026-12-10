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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:43:16 CtxDynE.m');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__dynamic_call();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

Future<void> flow_call_through_ref__dynamic_call() async {
  p('fixture.dart:54:14 flow_call_through_ref__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fxflow_call_through_ref__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__dynamic_fn? next;
  int get v {
    p('fixture.dart:66:11 Fxflow_call_through_ref__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:70:7 Fxflow_call_through_ref__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:74:8 Fxflow_call_through_ref__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:78:7 Fxflow_call_through_ref__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:82:7 Fxflow_call_through_ref__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:86:7 Fxflow_call_through_ref__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:92:14 ctxDynFnE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__dynamic_fn();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> flow_call_through_ref__dynamic_fn() async {
  p('fixture.dart:102:14 flow_call_through_ref__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fxflow_call_through_ref__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__fn_apply? next;
  int get v {
    p('fixture.dart:114:11 Fxflow_call_through_ref__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:118:7 Fxflow_call_through_ref__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:122:8 Fxflow_call_through_ref__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:126:7 Fxflow_call_through_ref__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:130:7 Fxflow_call_through_ref__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:134:7 Fxflow_call_through_ref__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:140:14 ctxApplyE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__fn_apply();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> flow_call_through_ref__fn_apply() async {
  p('fixture.dart:150:14 flow_call_through_ref__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:188:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__dynamic_call();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:199:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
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

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:237:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__dynamic_fn();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:247:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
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

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:285:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__fn_apply();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:295:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fxflow_call_through_ref_string__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__dynamic_call? next;
  String get v {
    p('fixture.dart:306:14 Fxflow_call_through_ref_string__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:310:7 Fxflow_call_through_ref_string__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:314:8 Fxflow_call_through_ref_string__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:318:10 Fxflow_call_through_ref_string__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:322:10 Fxflow_call_through_ref_string__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:326:10 Fxflow_call_through_ref_string__dynamic_call.call');
    return a;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:333:16 CtxDynSE.m');
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_call_through_ref_string__dynamic_call();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  }
}

Future<void> flow_call_through_ref_string__dynamic_call() async {
  p('fixture.dart:344:14 flow_call_through_ref_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fxflow_call_through_ref_string__dynamic_fn {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__dynamic_fn? next;
  String get v {
    p('fixture.dart:356:14 Fxflow_call_through_ref_string__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:360:7 Fxflow_call_through_ref_string__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:364:8 Fxflow_call_through_ref_string__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:368:10 Fxflow_call_through_ref_string__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:372:10 Fxflow_call_through_ref_string__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:376:10 Fxflow_call_through_ref_string__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:382:14 ctxDynFnSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__dynamic_fn();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_call_through_ref_string__dynamic_fn() async {
  p('fixture.dart:392:14 flow_call_through_ref_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fxflow_call_through_ref_string__fn_apply {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__fn_apply? next;
  String get v {
    p('fixture.dart:404:14 Fxflow_call_through_ref_string__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:408:7 Fxflow_call_through_ref_string__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:412:8 Fxflow_call_through_ref_string__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:416:10 Fxflow_call_through_ref_string__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:420:10 Fxflow_call_through_ref_string__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:424:10 Fxflow_call_through_ref_string__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:430:14 ctxApplySE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__fn_apply();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> flow_call_through_ref_string__fn_apply() async {
  p('fixture.dart:440:14 flow_call_through_ref_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fxctrl_2__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__dynamic_call? next;
  String get v {
    p('fixture.dart:451:14 Fxctrl_2__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:455:7 Fxctrl_2__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:459:8 Fxctrl_2__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:463:10 Fxctrl_2__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:467:10 Fxctrl_2__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:471:10 Fxctrl_2__dynamic_call.call');
    return a;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:478:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__dynamic_call();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:489:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Fxctrl_2__dynamic_fn {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__dynamic_fn? next;
  String get v {
    p('fixture.dart:501:14 Fxctrl_2__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:505:7 Fxctrl_2__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:509:8 Fxctrl_2__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:513:10 Fxctrl_2__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:517:10 Fxctrl_2__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:521:10 Fxctrl_2__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:527:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__dynamic_fn();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:537:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Fxctrl_2__fn_apply {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__fn_apply? next;
  String get v {
    p('fixture.dart:549:14 Fxctrl_2__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:553:7 Fxctrl_2__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:557:8 Fxctrl_2__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:561:10 Fxctrl_2__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:565:10 Fxctrl_2__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:569:10 Fxctrl_2__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:575:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__fn_apply();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:585:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_call_through_ref__dynamic_call': flow_call_through_ref__dynamic_call, 'flow_call_through_ref__dynamic_fn': flow_call_through_ref__dynamic_fn, 'flow_call_through_ref__fn_apply': flow_call_through_ref__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_call_through_ref_string__dynamic_call': flow_call_through_ref_string__dynamic_call, 'flow_call_through_ref_string__dynamic_fn': flow_call_through_ref_string__dynamic_fn, 'flow_call_through_ref_string__fn_apply': flow_call_through_ref_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
