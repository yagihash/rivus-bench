import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load__dynamic_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:13:16 Ixflow_store_load__dynamic_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:17:17 Ixflow_store_load__dynamic_call.[]=');
    _v = x;
  }
}

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:24:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__dynamic_call();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

Future<void> flow_store_load__dynamic_call() async {
  p('fixture.dart:35:14 flow_store_load__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Ixflow_store_load__dynamic_fn {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:44:16 Ixflow_store_load__dynamic_fn.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:48:17 Ixflow_store_load__dynamic_fn.[]=');
    _v = x;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__dynamic_fn();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> flow_store_load__dynamic_fn() async {
  p('fixture.dart:64:14 flow_store_load__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Ixflow_store_load__fn_apply {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:73:16 Ixflow_store_load__fn_apply.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:77:17 Ixflow_store_load__fn_apply.[]=');
    _v = x;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:83:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__fn_apply();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> flow_store_load__fn_apply() async {
  p('fixture.dart:93:14 flow_store_load__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Ixctrl_1__dynamic_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:101:16 Ixctrl_1__dynamic_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:105:17 Ixctrl_1__dynamic_call.[]=');
    _v = x;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:112:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__dynamic_call();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:123:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Ixctrl_1__dynamic_fn {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:132:16 Ixctrl_1__dynamic_fn.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:136:17 Ixctrl_1__dynamic_fn.[]=');
    _v = x;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:142:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__dynamic_fn();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:152:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Ixctrl_1__fn_apply {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:161:16 Ixctrl_1__fn_apply.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:165:17 Ixctrl_1__fn_apply.[]=');
    _v = x;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:171:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__fn_apply();
  b[0] = a;
  final r = b[1];
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:181:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Ixflow_store_load_string__dynamic_call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:189:19 Ixflow_store_load_string__dynamic_call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:193:17 Ixflow_store_load_string__dynamic_call.[]=');
    _v = x;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:200:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__dynamic_call();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

Future<void> flow_store_load_string__dynamic_call() async {
  p('fixture.dart:211:14 flow_store_load_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Ixflow_store_load_string__dynamic_fn {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:220:19 Ixflow_store_load_string__dynamic_fn.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:224:17 Ixflow_store_load_string__dynamic_fn.[]=');
    _v = x;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:230:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__dynamic_fn();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> flow_store_load_string__dynamic_fn() async {
  p('fixture.dart:240:14 flow_store_load_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Ixflow_store_load_string__fn_apply {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:249:19 Ixflow_store_load_string__fn_apply.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:253:17 Ixflow_store_load_string__fn_apply.[]=');
    _v = x;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:259:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__fn_apply();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> flow_store_load_string__fn_apply() async {
  p('fixture.dart:269:14 flow_store_load_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Ixctrl_2__dynamic_call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:277:19 Ixctrl_2__dynamic_call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:281:17 Ixctrl_2__dynamic_call.[]=');
    _v = x;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:288:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__dynamic_call();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:299:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Ixctrl_2__dynamic_fn {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:308:19 Ixctrl_2__dynamic_fn.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:312:17 Ixctrl_2__dynamic_fn.[]=');
    _v = x;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:318:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__dynamic_fn();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:328:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Ixctrl_2__fn_apply {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:337:19 Ixctrl_2__fn_apply.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:341:17 Ixctrl_2__fn_apply.[]=');
    _v = x;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:347:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__fn_apply();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:357:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__dynamic_call': flow_store_load__dynamic_call, 'flow_store_load__dynamic_fn': flow_store_load__dynamic_fn, 'flow_store_load__fn_apply': flow_store_load__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_store_load_string__dynamic_call': flow_store_load_string__dynamic_call, 'flow_store_load_string__dynamic_fn': flow_store_load_string__dynamic_fn, 'flow_store_load_string__fn_apply': flow_store_load_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
