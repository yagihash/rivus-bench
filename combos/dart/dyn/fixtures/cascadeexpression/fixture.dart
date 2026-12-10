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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:43:16 CtxDynE.m');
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
    sink(r);
  }
}

Future<void> flow_section_field__dynamic_call() async {
  p('fixture.dart:60:14 flow_section_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fxflow_section_field__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__dynamic_fn? next;
  int get v {
    p('fixture.dart:72:11 Fxflow_section_field__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:76:7 Fxflow_section_field__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:80:8 Fxflow_section_field__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:84:7 Fxflow_section_field__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:88:7 Fxflow_section_field__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:92:7 Fxflow_section_field__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:98:14 ctxDynFnE');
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
  sink(r);
}

Future<void> flow_section_field__dynamic_fn() async {
  p('fixture.dart:114:14 flow_section_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fxflow_section_field__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_section_field__fn_apply? next;
  int get v {
    p('fixture.dart:126:11 Fxflow_section_field__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:130:7 Fxflow_section_field__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:134:8 Fxflow_section_field__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:138:7 Fxflow_section_field__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:142:7 Fxflow_section_field__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:146:7 Fxflow_section_field__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:152:14 ctxApplyE');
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
  sink(r);
}

Future<void> flow_section_field__fn_apply() async {
  p('fixture.dart:168:14 flow_section_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Fxflow_null_aware_cond__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__dynamic_call? next;
  int get v {
    p('fixture.dart:179:11 Fxflow_null_aware_cond__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:183:7 Fxflow_null_aware_cond__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:187:8 Fxflow_null_aware_cond__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:191:7 Fxflow_null_aware_cond__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:195:7 Fxflow_null_aware_cond__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:199:7 Fxflow_null_aware_cond__dynamic_call.call');
    return a;
  }
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:206:16 CtxDynI.m');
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
    sink(r);
  }
}

Future<void> flow_null_aware_cond__dynamic_call() async {
  p('fixture.dart:223:14 flow_null_aware_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

class Fxflow_null_aware_cond__dynamic_fn {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__dynamic_fn? next;
  int get v {
    p('fixture.dart:235:11 Fxflow_null_aware_cond__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:239:7 Fxflow_null_aware_cond__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:243:8 Fxflow_null_aware_cond__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:247:7 Fxflow_null_aware_cond__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:251:7 Fxflow_null_aware_cond__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:255:7 Fxflow_null_aware_cond__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:261:14 ctxDynFnI');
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
  sink(r);
}

Future<void> flow_null_aware_cond__dynamic_fn() async {
  p('fixture.dart:277:14 flow_null_aware_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

class Fxflow_null_aware_cond__fn_apply {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_null_aware_cond__fn_apply? next;
  int get v {
    p('fixture.dart:289:11 Fxflow_null_aware_cond__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:293:7 Fxflow_null_aware_cond__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:297:8 Fxflow_null_aware_cond__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:301:7 Fxflow_null_aware_cond__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:305:7 Fxflow_null_aware_cond__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:309:7 Fxflow_null_aware_cond__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:315:14 ctxApplyI');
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
  sink(r);
}

Future<void> flow_null_aware_cond__fn_apply() async {
  p('fixture.dart:331:14 flow_null_aware_cond__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class Fxctrl_1__dynamic_call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__dynamic_call? next;
  int get v {
    p('fixture.dart:342:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:346:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:350:8 Fxctrl_1__dynamic_call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:354:7 Fxctrl_1__dynamic_call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:358:7 Fxctrl_1__dynamic_call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:362:7 Fxctrl_1__dynamic_call.call');
    return a;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:369:16 CtxDynC.m');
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
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:386:14 ctrl_1__dynamic_call');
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
    p('fixture.dart:398:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:402:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:406:8 Fxctrl_1__dynamic_fn.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:410:7 Fxctrl_1__dynamic_fn.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:414:7 Fxctrl_1__dynamic_fn.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:418:7 Fxctrl_1__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:424:14 ctxDynFnC');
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
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:440:14 ctrl_1__dynamic_fn');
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
    p('fixture.dart:452:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:456:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:460:8 Fxctrl_1__fn_apply.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:464:7 Fxctrl_1__fn_apply.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:468:7 Fxctrl_1__fn_apply.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:472:7 Fxctrl_1__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:478:14 ctxApplyC');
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
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:494:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fxflow_section_field_string__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__dynamic_call? next;
  String get v {
    p('fixture.dart:505:14 Fxflow_section_field_string__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:509:7 Fxflow_section_field_string__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:513:8 Fxflow_section_field_string__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:517:10 Fxflow_section_field_string__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:521:10 Fxflow_section_field_string__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:525:10 Fxflow_section_field_string__dynamic_call.call');
    return a;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:532:16 CtxDynSE.m');
    final c = 40;
    final u = "c50";
    final a = ctxSrc;
    final b = "c20";
    final w = "c30";
    final o = Fxflow_section_field_string__dynamic_call()
      ..f = a
      ..v = b;
    final Fxflow_section_field_string__dynamic_call? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

Future<void> flow_section_field_string__dynamic_call() async {
  p('fixture.dart:549:14 flow_section_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fxflow_section_field_string__dynamic_fn {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__dynamic_fn? next;
  String get v {
    p('fixture.dart:561:14 Fxflow_section_field_string__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:565:7 Fxflow_section_field_string__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:569:8 Fxflow_section_field_string__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:573:10 Fxflow_section_field_string__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:577:10 Fxflow_section_field_string__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:581:10 Fxflow_section_field_string__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:587:14 ctxDynFnSE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__dynamic_fn()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__dynamic_fn? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__dynamic_fn() async {
  p('fixture.dart:603:14 flow_section_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fxflow_section_field_string__fn_apply {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_section_field_string__fn_apply? next;
  String get v {
    p('fixture.dart:615:14 Fxflow_section_field_string__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:619:7 Fxflow_section_field_string__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:623:8 Fxflow_section_field_string__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:627:10 Fxflow_section_field_string__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:631:10 Fxflow_section_field_string__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:635:10 Fxflow_section_field_string__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:641:14 ctxApplySE');
  final c = 40;
  final u = "c50";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  final o = Fxflow_section_field_string__fn_apply()
    ..f = a
    ..v = b;
  final Fxflow_section_field_string__fn_apply? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> flow_section_field_string__fn_apply() async {
  p('fixture.dart:657:14 flow_section_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fxctrl_2__dynamic_call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__dynamic_call? next;
  String get v {
    p('fixture.dart:668:14 Fxctrl_2__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:672:7 Fxctrl_2__dynamic_call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:676:8 Fxctrl_2__dynamic_call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:680:10 Fxctrl_2__dynamic_call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:684:10 Fxctrl_2__dynamic_call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:688:10 Fxctrl_2__dynamic_call.call');
    return a;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:695:16 CtxDynSC.m');
    final c = 40;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final w = "c30";
    final o = Fxctrl_2__dynamic_call()
      ..f = a
      ..v = b;
    final Fxctrl_2__dynamic_call? n = c >= 0 && d() ? o : null;
    n?..put(w);
    final r = o.f + o.v + o.h;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:712:14 ctrl_2__dynamic_call');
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
    p('fixture.dart:724:14 Fxctrl_2__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:728:7 Fxctrl_2__dynamic_fn.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:732:8 Fxctrl_2__dynamic_fn.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:736:10 Fxctrl_2__dynamic_fn.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:740:10 Fxctrl_2__dynamic_fn.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:744:10 Fxctrl_2__dynamic_fn.call');
    return a;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:750:14 ctxDynFnSC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__dynamic_fn()
    ..f = a
    ..v = b;
  final Fxctrl_2__dynamic_fn? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:766:14 ctrl_2__dynamic_fn');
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
    p('fixture.dart:778:14 Fxctrl_2__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:782:7 Fxctrl_2__fn_apply.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:786:8 Fxctrl_2__fn_apply.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:790:10 Fxctrl_2__fn_apply.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:794:10 Fxctrl_2__fn_apply.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:798:10 Fxctrl_2__fn_apply.call');
    return a;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:804:14 ctxApplySC');
  final c = 40;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  final o = Fxctrl_2__fn_apply()
    ..f = a
    ..v = b;
  final Fxctrl_2__fn_apply? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:820:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_section_field__dynamic_call': flow_section_field__dynamic_call, 'flow_section_field__dynamic_fn': flow_section_field__dynamic_fn, 'flow_section_field__fn_apply': flow_section_field__fn_apply, 'flow_null_aware_cond__dynamic_call': flow_null_aware_cond__dynamic_call, 'flow_null_aware_cond__dynamic_fn': flow_null_aware_cond__dynamic_fn, 'flow_null_aware_cond__fn_apply': flow_null_aware_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_section_field_string__dynamic_call': flow_section_field_string__dynamic_call, 'flow_section_field_string__dynamic_fn': flow_section_field_string__dynamic_fn, 'flow_section_field_string__fn_apply': flow_section_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
