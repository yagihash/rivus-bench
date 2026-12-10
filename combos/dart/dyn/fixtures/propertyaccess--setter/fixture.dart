import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_set_get__dynamic_call {
  int _v = 0;
  int get v {
    p('fixture.dart:13:11 Bxflow_set_get__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:17:7 Bxflow_set_get__dynamic_call.v');
    _v = x;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:24:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__dynamic_call();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

Future<void> flow_set_get__dynamic_call() async {
  p('fixture.dart:35:14 flow_set_get__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Bxflow_set_get__dynamic_fn {
  int _v = 0;
  int get v {
    p('fixture.dart:44:11 Bxflow_set_get__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:48:7 Bxflow_set_get__dynamic_fn.v');
    _v = x;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__dynamic_fn();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> flow_set_get__dynamic_fn() async {
  p('fixture.dart:64:14 flow_set_get__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Bxflow_set_get__fn_apply {
  int _v = 0;
  int get v {
    p('fixture.dart:73:11 Bxflow_set_get__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:77:7 Bxflow_set_get__fn_apply.v');
    _v = x;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:83:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__fn_apply();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> flow_set_get__fn_apply() async {
  p('fixture.dart:93:14 flow_set_get__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Bxctrl_1__dynamic_call {
  int _v = 0;
  int get v {
    p('fixture.dart:101:11 Bxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:105:7 Bxctrl_1__dynamic_call.v');
    _v = x;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:112:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__dynamic_call();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:123:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Bxctrl_1__dynamic_fn {
  int _v = 0;
  int get v {
    p('fixture.dart:132:11 Bxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:136:7 Bxctrl_1__dynamic_fn.v');
    _v = x;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:142:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__dynamic_fn();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:152:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Bxctrl_1__fn_apply {
  int _v = 0;
  int get v {
    p('fixture.dart:161:11 Bxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:165:7 Bxctrl_1__fn_apply.v');
    _v = x;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:171:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__fn_apply();
  b.v = a;
  final r = b.v;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:181:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Bxflow_set_get_string__dynamic_call {
  String _v = "";
  String get v {
    p('fixture.dart:189:14 Bxflow_set_get_string__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:193:7 Bxflow_set_get_string__dynamic_call.v');
    _v = x;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:200:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_set_get_string__dynamic_call();
    b.v = a;
    final r = b.v;
    sinkString(r);
  }
}

Future<void> flow_set_get_string__dynamic_call() async {
  p('fixture.dart:211:14 flow_set_get_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Bxflow_set_get_string__dynamic_fn {
  String _v = "";
  String get v {
    p('fixture.dart:220:14 Bxflow_set_get_string__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:224:7 Bxflow_set_get_string__dynamic_fn.v');
    _v = x;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:230:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__dynamic_fn();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_set_get_string__dynamic_fn() async {
  p('fixture.dart:240:14 flow_set_get_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Bxflow_set_get_string__fn_apply {
  String _v = "";
  String get v {
    p('fixture.dart:249:14 Bxflow_set_get_string__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:253:7 Bxflow_set_get_string__fn_apply.v');
    _v = x;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:259:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__fn_apply();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> flow_set_get_string__fn_apply() async {
  p('fixture.dart:269:14 flow_set_get_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Bxctrl_2__dynamic_call {
  String _v = "";
  String get v {
    p('fixture.dart:277:14 Bxctrl_2__dynamic_call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:281:7 Bxctrl_2__dynamic_call.v');
    _v = x;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:288:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__dynamic_call();
    b.v = a;
    final r = b.v;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:299:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Bxctrl_2__dynamic_fn {
  String _v = "";
  String get v {
    p('fixture.dart:308:14 Bxctrl_2__dynamic_fn.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:312:7 Bxctrl_2__dynamic_fn.v');
    _v = x;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:318:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__dynamic_fn();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:328:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Bxctrl_2__fn_apply {
  String _v = "";
  String get v {
    p('fixture.dart:337:14 Bxctrl_2__fn_apply.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:341:7 Bxctrl_2__fn_apply.v');
    _v = x;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:347:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__fn_apply();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:357:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_set_get__dynamic_call': flow_set_get__dynamic_call, 'flow_set_get__dynamic_fn': flow_set_get__dynamic_fn, 'flow_set_get__fn_apply': flow_set_get__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_set_get_string__dynamic_call': flow_set_get_string__dynamic_call, 'flow_set_get_string__dynamic_fn': flow_set_get_string__dynamic_fn, 'flow_set_get_string__fn_apply': flow_set_get_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
