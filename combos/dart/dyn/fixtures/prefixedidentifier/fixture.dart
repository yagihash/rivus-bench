import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_prefixed_field__dynamic_call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:15:11 Fxflow_prefixed_field__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Fxflow_prefixed_field__dynamic_call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:23:18 Fxflow_prefixed_field__dynamic_call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:27:14 Fxflow_prefixed_field__dynamic_call.s');
    _s = x;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:34:16 CtxDynE.m');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__dynamic_call();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__dynamic_call.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__dynamic_call.s;
    sink(x + y + z);
  }
}

Future<void> flow_prefixed_field__dynamic_call() async {
  p('fixture.dart:51:14 flow_prefixed_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Fxflow_prefixed_field__dynamic_fn {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:62:11 Fxflow_prefixed_field__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:66:7 Fxflow_prefixed_field__dynamic_fn.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:70:18 Fxflow_prefixed_field__dynamic_fn.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:74:14 Fxflow_prefixed_field__dynamic_fn.s');
    _s = x;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:80:14 ctxDynFnE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__dynamic_fn();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__dynamic_fn.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__dynamic_fn.s;
  sink(x + y + z);
}

Future<void> flow_prefixed_field__dynamic_fn() async {
  p('fixture.dart:96:14 flow_prefixed_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Fxflow_prefixed_field__fn_apply {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:107:11 Fxflow_prefixed_field__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:111:7 Fxflow_prefixed_field__fn_apply.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:115:18 Fxflow_prefixed_field__fn_apply.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:119:14 Fxflow_prefixed_field__fn_apply.s');
    _s = x;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:125:14 ctxApplyE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__fn_apply();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__fn_apply.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__fn_apply.s;
  sink(x + y + z);
}

Future<void> flow_prefixed_field__fn_apply() async {
  p('fixture.dart:141:14 flow_prefixed_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Fxctrl_1__dynamic_call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:151:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:155:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:159:18 Fxctrl_1__dynamic_call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:163:14 Fxctrl_1__dynamic_call.s');
    _s = x;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:170:16 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__dynamic_call();
    o.f = a;
    o.v = b;
    Fxctrl_1__dynamic_call.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__dynamic_call.s;
    sink(x + y + z);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:187:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Fxctrl_1__dynamic_fn {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:198:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:202:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:206:18 Fxctrl_1__dynamic_fn.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:210:14 Fxctrl_1__dynamic_fn.s');
    _s = x;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:216:14 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__dynamic_fn();
  o.f = a;
  o.v = b;
  Fxctrl_1__dynamic_fn.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__dynamic_fn.s;
  sink(x + y + z);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:232:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Fxctrl_1__fn_apply {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:243:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:247:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:251:18 Fxctrl_1__fn_apply.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:255:14 Fxctrl_1__fn_apply.s');
    _s = x;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:261:14 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__fn_apply();
  o.f = a;
  o.v = b;
  Fxctrl_1__fn_apply.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__fn_apply.s;
  sink(x + y + z);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:277:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Fxflow_prefixed_field_string__dynamic_call {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:287:14 Fxflow_prefixed_field_string__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:291:7 Fxflow_prefixed_field_string__dynamic_call.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:295:21 Fxflow_prefixed_field_string__dynamic_call.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:299:14 Fxflow_prefixed_field_string__dynamic_call.s');
    _s = x;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:306:16 CtxDynSE.m');
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final c = "c30";
    final o = Fxflow_prefixed_field_string__dynamic_call();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field_string__dynamic_call.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field_string__dynamic_call.s;
    sinkString(x + y + z);
  }
}

Future<void> flow_prefixed_field_string__dynamic_call() async {
  p('fixture.dart:323:14 flow_prefixed_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Fxflow_prefixed_field_string__dynamic_fn {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:334:14 Fxflow_prefixed_field_string__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:338:7 Fxflow_prefixed_field_string__dynamic_fn.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:342:21 Fxflow_prefixed_field_string__dynamic_fn.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:346:14 Fxflow_prefixed_field_string__dynamic_fn.s');
    _s = x;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:352:14 ctxDynFnSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__dynamic_fn();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__dynamic_fn.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__dynamic_fn.s;
  sinkString(x + y + z);
}

Future<void> flow_prefixed_field_string__dynamic_fn() async {
  p('fixture.dart:368:14 flow_prefixed_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Fxflow_prefixed_field_string__fn_apply {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:379:14 Fxflow_prefixed_field_string__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:383:7 Fxflow_prefixed_field_string__fn_apply.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:387:21 Fxflow_prefixed_field_string__fn_apply.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:391:14 Fxflow_prefixed_field_string__fn_apply.s');
    _s = x;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:397:14 ctxApplySE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__fn_apply();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__fn_apply.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__fn_apply.s;
  sinkString(x + y + z);
}

Future<void> flow_prefixed_field_string__fn_apply() async {
  p('fixture.dart:413:14 flow_prefixed_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Fxctrl_2__dynamic_call {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:423:14 Fxctrl_2__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:427:7 Fxctrl_2__dynamic_call.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:431:21 Fxctrl_2__dynamic_call.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:435:14 Fxctrl_2__dynamic_call.s');
    _s = x;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:442:16 CtxDynSC.m');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final c = "c30";
    final o = Fxctrl_2__dynamic_call();
    o.f = a;
    o.v = b;
    Fxctrl_2__dynamic_call.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_2__dynamic_call.s;
    sinkString(x + y + z);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:459:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Fxctrl_2__dynamic_fn {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:470:14 Fxctrl_2__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:474:7 Fxctrl_2__dynamic_fn.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:478:21 Fxctrl_2__dynamic_fn.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:482:14 Fxctrl_2__dynamic_fn.s');
    _s = x;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:488:14 ctxDynFnSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__dynamic_fn();
  o.f = a;
  o.v = b;
  Fxctrl_2__dynamic_fn.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__dynamic_fn.s;
  sinkString(x + y + z);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:504:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Fxctrl_2__fn_apply {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:515:14 Fxctrl_2__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:519:7 Fxctrl_2__fn_apply.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:523:21 Fxctrl_2__fn_apply.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:527:14 Fxctrl_2__fn_apply.s');
    _s = x;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:533:14 ctxApplySC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__fn_apply();
  o.f = a;
  o.v = b;
  Fxctrl_2__fn_apply.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__fn_apply.s;
  sinkString(x + y + z);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:549:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__dynamic_call': flow_prefixed_field__dynamic_call, 'flow_prefixed_field__dynamic_fn': flow_prefixed_field__dynamic_fn, 'flow_prefixed_field__fn_apply': flow_prefixed_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_prefixed_field_string__dynamic_call': flow_prefixed_field_string__dynamic_call, 'flow_prefixed_field_string__dynamic_fn': flow_prefixed_field_string__dynamic_fn, 'flow_prefixed_field_string__fn_apply': flow_prefixed_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
