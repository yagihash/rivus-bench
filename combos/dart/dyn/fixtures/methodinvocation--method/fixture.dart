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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:43:16 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_method_arg__dynamic_call();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

Future<void> flow_method_arg__dynamic_call() async {
  p('fixture.dart:55:14 flow_method_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fxflow_method_arg__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__dynamic_fn? next;
  int get v {
    p('fixture.dart:67:11 Fxflow_method_arg__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:71:7 Fxflow_method_arg__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:75:8 Fxflow_method_arg__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:79:7 Fxflow_method_arg__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:83:7 Fxflow_method_arg__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:87:7 Fxflow_method_arg__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:93:14 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__dynamic_fn();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> flow_method_arg__dynamic_fn() async {
  p('fixture.dart:104:14 flow_method_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fxflow_method_arg__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_method_arg__fn_apply? next;
  int get v {
    p('fixture.dart:116:11 Fxflow_method_arg__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:120:7 Fxflow_method_arg__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:124:8 Fxflow_method_arg__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:128:7 Fxflow_method_arg__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:132:7 Fxflow_method_arg__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:136:7 Fxflow_method_arg__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:142:14 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_method_arg__fn_apply();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> flow_method_arg__fn_apply() async {
  p('fixture.dart:153:14 flow_method_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:191:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__dynamic_call();
    o.f = b;
    final r = o.addf(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:203:14 ctrl_1__dynamic_call');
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

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:241:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__dynamic_fn();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:252:14 ctrl_1__dynamic_fn');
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

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:290:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__fn_apply();
  o.f = b;
  final r = o.addf(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:301:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fxflow_method_arg_string__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__dynamic_call? next;
  String get v {
    p('fixture.dart:312:14 Fxflow_method_arg_string__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:316:7 Fxflow_method_arg_string__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:320:8 Fxflow_method_arg_string__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:324:10 Fxflow_method_arg_string__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:328:10 Fxflow_method_arg_string__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:332:10 Fxflow_method_arg_string__dynamic_call.call');
    return a;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:339:16 CtxDynSE.m');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_method_arg_string__dynamic_call();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

Future<void> flow_method_arg_string__dynamic_call() async {
  p('fixture.dart:351:14 flow_method_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fxflow_method_arg_string__dynamic_fn {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__dynamic_fn? next;
  String get v {
    p('fixture.dart:363:14 Fxflow_method_arg_string__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:367:7 Fxflow_method_arg_string__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:371:8 Fxflow_method_arg_string__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:375:10 Fxflow_method_arg_string__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:379:10 Fxflow_method_arg_string__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:383:10 Fxflow_method_arg_string__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:389:14 ctxDynFnSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__dynamic_fn();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__dynamic_fn() async {
  p('fixture.dart:400:14 flow_method_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fxflow_method_arg_string__fn_apply {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_method_arg_string__fn_apply? next;
  String get v {
    p('fixture.dart:412:14 Fxflow_method_arg_string__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:416:7 Fxflow_method_arg_string__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:420:8 Fxflow_method_arg_string__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:424:10 Fxflow_method_arg_string__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:428:10 Fxflow_method_arg_string__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:432:10 Fxflow_method_arg_string__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:438:14 ctxApplySE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_method_arg_string__fn_apply();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> flow_method_arg_string__fn_apply() async {
  p('fixture.dart:449:14 flow_method_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fxctrl_2__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__dynamic_call? next;
  String get v {
    p('fixture.dart:460:14 Fxctrl_2__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:464:7 Fxctrl_2__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:468:8 Fxctrl_2__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:472:10 Fxctrl_2__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:476:10 Fxctrl_2__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:480:10 Fxctrl_2__dynamic_call.call');
    return a;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:487:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__dynamic_call();
    o.f = b;
    final r = o.addf(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:499:14 ctrl_2__dynamic_call');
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
    p('fixture.dart:511:14 Fxctrl_2__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:515:7 Fxctrl_2__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:519:8 Fxctrl_2__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:523:10 Fxctrl_2__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:527:10 Fxctrl_2__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:531:10 Fxctrl_2__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:537:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__dynamic_fn();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:548:14 ctrl_2__dynamic_fn');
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
    p('fixture.dart:560:14 Fxctrl_2__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:564:7 Fxctrl_2__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:568:8 Fxctrl_2__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:572:10 Fxctrl_2__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:576:10 Fxctrl_2__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:580:10 Fxctrl_2__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:586:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__fn_apply();
  o.f = b;
  final r = o.addf(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:597:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg__dynamic_call': flow_method_arg__dynamic_call, 'flow_method_arg__dynamic_fn': flow_method_arg__dynamic_fn, 'flow_method_arg__fn_apply': flow_method_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_method_arg_string__dynamic_call': flow_method_arg_string__dynamic_call, 'flow_method_arg_string__dynamic_fn': flow_method_arg_string__dynamic_fn, 'flow_method_arg_string__fn_apply': flow_method_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
