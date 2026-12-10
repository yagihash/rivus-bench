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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:24:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__dynamic_call();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

Future<void> flow_store_load__dynamic_call() async {
  p('fixture.dart:35:14 flow_store_load__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__dynamic_fn {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:45:16 Ixflow_store_load__dynamic_fn.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:49:17 Ixflow_store_load__dynamic_fn.[]=');
    _v = x;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__dynamic_fn();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> flow_store_load__dynamic_fn() async {
  p('fixture.dart:65:14 flow_store_load__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Ixflow_store_load__fn_apply {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:75:16 Ixflow_store_load__fn_apply.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:79:17 Ixflow_store_load__fn_apply.[]=');
    _v = x;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:85:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__fn_apply();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> flow_store_load__fn_apply() async {
  p('fixture.dart:95:14 flow_store_load__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Ixctrl_1__dynamic_call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:104:16 Ixctrl_1__dynamic_call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:108:17 Ixctrl_1__dynamic_call.[]=');
    _v = x;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:115:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__dynamic_call();
    b[0] = a;
    final r = b[1];
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Ixctrl_1__dynamic_fn {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:136:16 Ixctrl_1__dynamic_fn.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:140:17 Ixctrl_1__dynamic_fn.[]=');
    _v = x;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:146:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__dynamic_fn();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:156:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Ixctrl_1__fn_apply {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:166:16 Ixctrl_1__fn_apply.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:170:17 Ixctrl_1__fn_apply.[]=');
    _v = x;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:176:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__fn_apply();
  b[0] = a;
  final r = b[1];
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:186:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__dynamic_call': flow_store_load__dynamic_call, 'flow_store_load__dynamic_fn': flow_store_load__dynamic_fn, 'flow_store_load__fn_apply': flow_store_load__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
