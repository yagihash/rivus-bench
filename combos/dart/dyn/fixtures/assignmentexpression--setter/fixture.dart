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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:43:16 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final o = Fxflow_setter_arg__dynamic_call();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

Future<void> flow_setter_arg__dynamic_call() async {
  p('fixture.dart:56:14 flow_setter_arg__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fxflow_setter_arg__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__dynamic_fn? next;
  int get v {
    p('fixture.dart:68:11 Fxflow_setter_arg__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:72:7 Fxflow_setter_arg__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:76:8 Fxflow_setter_arg__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:80:7 Fxflow_setter_arg__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:84:7 Fxflow_setter_arg__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:88:7 Fxflow_setter_arg__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:94:14 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__dynamic_fn();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> flow_setter_arg__dynamic_fn() async {
  p('fixture.dart:106:14 flow_setter_arg__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fxflow_setter_arg__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_setter_arg__fn_apply? next;
  int get v {
    p('fixture.dart:118:11 Fxflow_setter_arg__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:122:7 Fxflow_setter_arg__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:126:8 Fxflow_setter_arg__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:130:7 Fxflow_setter_arg__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:134:7 Fxflow_setter_arg__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:138:7 Fxflow_setter_arg__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:144:14 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final o = Fxflow_setter_arg__fn_apply();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> flow_setter_arg__fn_apply() async {
  p('fixture.dart:156:14 flow_setter_arg__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:194:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fxctrl_1__dynamic_call();
    o.v = a;
    o.v += b;
    final r = o.v;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:207:14 ctrl_1__dynamic_call');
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

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:245:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__dynamic_fn();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:257:14 ctrl_1__dynamic_fn');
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

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:295:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fxctrl_1__fn_apply();
  o.v = a;
  o.v += b;
  final r = o.v;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:307:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fxflow_setter_arg_string__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__dynamic_call? next;
  String get v {
    p('fixture.dart:318:14 Fxflow_setter_arg_string__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:322:7 Fxflow_setter_arg_string__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:326:8 Fxflow_setter_arg_string__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:330:10 Fxflow_setter_arg_string__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:334:10 Fxflow_setter_arg_string__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:338:10 Fxflow_setter_arg_string__dynamic_call.call');
    return a;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:345:16 CtxDynSE.m');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final o = Fxflow_setter_arg_string__dynamic_call();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  }
}

Future<void> flow_setter_arg_string__dynamic_call() async {
  p('fixture.dart:358:14 flow_setter_arg_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fxflow_setter_arg_string__dynamic_fn {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__dynamic_fn? next;
  String get v {
    p('fixture.dart:370:14 Fxflow_setter_arg_string__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:374:7 Fxflow_setter_arg_string__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:378:8 Fxflow_setter_arg_string__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:382:10 Fxflow_setter_arg_string__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:386:10 Fxflow_setter_arg_string__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:390:10 Fxflow_setter_arg_string__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:396:14 ctxDynFnSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__dynamic_fn();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> flow_setter_arg_string__dynamic_fn() async {
  p('fixture.dart:408:14 flow_setter_arg_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fxflow_setter_arg_string__fn_apply {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_setter_arg_string__fn_apply? next;
  String get v {
    p('fixture.dart:420:14 Fxflow_setter_arg_string__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:424:7 Fxflow_setter_arg_string__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:428:8 Fxflow_setter_arg_string__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:432:10 Fxflow_setter_arg_string__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:436:10 Fxflow_setter_arg_string__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:440:10 Fxflow_setter_arg_string__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:446:14 ctxApplySE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final o = Fxflow_setter_arg_string__fn_apply();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> flow_setter_arg_string__fn_apply() async {
  p('fixture.dart:458:14 flow_setter_arg_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fxctrl_2__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__dynamic_call? next;
  String get v {
    p('fixture.dart:469:14 Fxctrl_2__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:473:7 Fxctrl_2__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:477:8 Fxctrl_2__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:481:10 Fxctrl_2__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:485:10 Fxctrl_2__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:489:10 Fxctrl_2__dynamic_call.call');
    return a;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:496:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fxctrl_2__dynamic_call();
    o.v = a;
    o.v += b;
    final r = o.v;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:509:14 ctrl_2__dynamic_call');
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
    p('fixture.dart:521:14 Fxctrl_2__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:525:7 Fxctrl_2__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:529:8 Fxctrl_2__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:533:10 Fxctrl_2__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:537:10 Fxctrl_2__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:541:10 Fxctrl_2__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:547:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__dynamic_fn();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:559:14 ctrl_2__dynamic_fn');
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
    p('fixture.dart:571:14 Fxctrl_2__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:575:7 Fxctrl_2__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:579:8 Fxctrl_2__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:583:10 Fxctrl_2__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:587:10 Fxctrl_2__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:591:10 Fxctrl_2__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:597:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fxctrl_2__fn_apply();
  o.v = a;
  o.v += b;
  final r = o.v;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:609:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg__dynamic_call': flow_setter_arg__dynamic_call, 'flow_setter_arg__dynamic_fn': flow_setter_arg__dynamic_fn, 'flow_setter_arg__fn_apply': flow_setter_arg__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_setter_arg_string__dynamic_call': flow_setter_arg_string__dynamic_call, 'flow_setter_arg_string__dynamic_fn': flow_setter_arg_string__dynamic_fn, 'flow_setter_arg_string__fn_apply': flow_setter_arg_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
