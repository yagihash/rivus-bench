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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:43:16 CtxDynE.m');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__dynamic_call();
    final r = o(a);
    sink(r);
  }
}

Future<void> flow_implicit_call_arg_result__dynamic_call() async {
  p('fixture.dart:53:14 flow_implicit_call_arg_result__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fxflow_implicit_call_arg_result__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__dynamic_fn? next;
  int get v {
    p('fixture.dart:65:11 Fxflow_implicit_call_arg_result__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:69:7 Fxflow_implicit_call_arg_result__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:73:8 Fxflow_implicit_call_arg_result__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:77:7 Fxflow_implicit_call_arg_result__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:81:7 Fxflow_implicit_call_arg_result__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:85:7 Fxflow_implicit_call_arg_result__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:91:14 ctxDynFnE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__dynamic_fn();
  final r = o(a);
  sink(r);
}

Future<void> flow_implicit_call_arg_result__dynamic_fn() async {
  p('fixture.dart:100:14 flow_implicit_call_arg_result__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fxflow_implicit_call_arg_result__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__fn_apply? next;
  int get v {
    p('fixture.dart:112:11 Fxflow_implicit_call_arg_result__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:116:7 Fxflow_implicit_call_arg_result__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:120:8 Fxflow_implicit_call_arg_result__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:124:7 Fxflow_implicit_call_arg_result__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:128:7 Fxflow_implicit_call_arg_result__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:132:7 Fxflow_implicit_call_arg_result__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:138:14 ctxApplyE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__fn_apply();
  final r = o(a);
  sink(r);
}

Future<void> flow_implicit_call_arg_result__fn_apply() async {
  p('fixture.dart:147:14 flow_implicit_call_arg_result__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Fxctrl_1__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__dynamic_call? next;
  int get v {
    p('fixture.dart:158:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:162:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:166:8 Fxctrl_1__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:170:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:174:7 Fxctrl_1__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:178:7 Fxctrl_1__dynamic_call.call');
    return a;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:185:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__dynamic_call();
    final r = o(a);
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:195:14 ctrl_1__dynamic_call');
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
    p('fixture.dart:207:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:211:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:215:8 Fxctrl_1__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:219:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:223:7 Fxctrl_1__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:227:7 Fxctrl_1__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:233:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__dynamic_fn();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:242:14 ctrl_1__dynamic_fn');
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
    p('fixture.dart:254:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:258:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:262:8 Fxctrl_1__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:266:7 Fxctrl_1__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:270:7 Fxctrl_1__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:274:7 Fxctrl_1__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:280:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__fn_apply();
  final r = o(a);
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:289:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fxflow_implicit_call_arg_result_string__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__dynamic_call? next;
  String get v {
    p('fixture.dart:300:14 Fxflow_implicit_call_arg_result_string__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:304:7 Fxflow_implicit_call_arg_result_string__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:308:8 Fxflow_implicit_call_arg_result_string__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:312:10 Fxflow_implicit_call_arg_result_string__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:316:10 Fxflow_implicit_call_arg_result_string__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:320:10 Fxflow_implicit_call_arg_result_string__dynamic_call.call');
    return a;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:327:16 CtxDynSE.m');
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result_string__dynamic_call();
    final r = o(a);
    sinkString(r);
  }
}

Future<void> flow_implicit_call_arg_result_string__dynamic_call() async {
  p('fixture.dart:337:14 flow_implicit_call_arg_result_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fxflow_implicit_call_arg_result_string__dynamic_fn {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__dynamic_fn? next;
  String get v {
    p('fixture.dart:349:14 Fxflow_implicit_call_arg_result_string__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:353:7 Fxflow_implicit_call_arg_result_string__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:357:8 Fxflow_implicit_call_arg_result_string__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:361:10 Fxflow_implicit_call_arg_result_string__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:365:10 Fxflow_implicit_call_arg_result_string__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:369:10 Fxflow_implicit_call_arg_result_string__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:375:14 ctxDynFnSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__dynamic_fn();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__dynamic_fn() async {
  p('fixture.dart:384:14 flow_implicit_call_arg_result_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fxflow_implicit_call_arg_result_string__fn_apply {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__fn_apply? next;
  String get v {
    p('fixture.dart:396:14 Fxflow_implicit_call_arg_result_string__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:400:7 Fxflow_implicit_call_arg_result_string__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:404:8 Fxflow_implicit_call_arg_result_string__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:408:10 Fxflow_implicit_call_arg_result_string__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:412:10 Fxflow_implicit_call_arg_result_string__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:416:10 Fxflow_implicit_call_arg_result_string__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:422:14 ctxApplySE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__fn_apply();
  final r = o(a);
  sinkString(r);
}

Future<void> flow_implicit_call_arg_result_string__fn_apply() async {
  p('fixture.dart:431:14 flow_implicit_call_arg_result_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fxctrl_2__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__dynamic_call? next;
  String get v {
    p('fixture.dart:442:14 Fxctrl_2__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:446:7 Fxctrl_2__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:450:8 Fxctrl_2__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:454:10 Fxctrl_2__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:458:10 Fxctrl_2__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:462:10 Fxctrl_2__dynamic_call.call');
    return a;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:469:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__dynamic_call();
    final r = o(a);
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:479:14 ctrl_2__dynamic_call');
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
    p('fixture.dart:491:14 Fxctrl_2__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:495:7 Fxctrl_2__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:499:8 Fxctrl_2__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:503:10 Fxctrl_2__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:507:10 Fxctrl_2__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:511:10 Fxctrl_2__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:517:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__dynamic_fn();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:526:14 ctrl_2__dynamic_fn');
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
    p('fixture.dart:538:14 Fxctrl_2__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:542:7 Fxctrl_2__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:546:8 Fxctrl_2__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:550:10 Fxctrl_2__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:554:10 Fxctrl_2__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:558:10 Fxctrl_2__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:564:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__fn_apply();
  final r = o(a);
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:573:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__dynamic_call': flow_implicit_call_arg_result__dynamic_call, 'flow_implicit_call_arg_result__dynamic_fn': flow_implicit_call_arg_result__dynamic_fn, 'flow_implicit_call_arg_result__fn_apply': flow_implicit_call_arg_result__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_implicit_call_arg_result_string__dynamic_call': flow_implicit_call_arg_result_string__dynamic_call, 'flow_implicit_call_arg_result_string__dynamic_fn': flow_implicit_call_arg_result_string__dynamic_fn, 'flow_implicit_call_arg_result_string__fn_apply': flow_implicit_call_arg_result_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
