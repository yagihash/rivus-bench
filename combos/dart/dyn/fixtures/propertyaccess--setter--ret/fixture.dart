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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:24:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__dynamic_call();
    b.v = a;
    final r = b.v;
    return r;
  }
}

Future<void> flow_set_get__dynamic_call() async {
  p('fixture.dart:35:14 flow_set_get__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Bxflow_set_get__dynamic_fn {
  int _v = 0;
  int get v {
    p('fixture.dart:45:11 Bxflow_set_get__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:49:7 Bxflow_set_get__dynamic_fn.v');
    _v = x;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__dynamic_fn();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> flow_set_get__dynamic_fn() async {
  p('fixture.dart:65:14 flow_set_get__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bxflow_set_get__fn_apply {
  int _v = 0;
  int get v {
    p('fixture.dart:75:11 Bxflow_set_get__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:79:7 Bxflow_set_get__fn_apply.v');
    _v = x;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:85:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__fn_apply();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> flow_set_get__fn_apply() async {
  p('fixture.dart:95:14 flow_set_get__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Bxctrl_1__dynamic_call {
  int _v = 0;
  int get v {
    p('fixture.dart:104:11 Bxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:108:7 Bxctrl_1__dynamic_call.v');
    _v = x;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:115:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__dynamic_call();
    b.v = a;
    final r = b.v;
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

class Bxctrl_1__dynamic_fn {
  int _v = 0;
  int get v {
    p('fixture.dart:136:11 Bxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:140:7 Bxctrl_1__dynamic_fn.v');
    _v = x;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:146:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__dynamic_fn();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:156:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Bxctrl_1__fn_apply {
  int _v = 0;
  int get v {
    p('fixture.dart:166:11 Bxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:170:7 Bxctrl_1__fn_apply.v');
    _v = x;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:176:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__fn_apply();
  b.v = a;
  final r = b.v;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:186:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_set_get__dynamic_call': flow_set_get__dynamic_call, 'flow_set_get__dynamic_fn': flow_set_get__dynamic_fn, 'flow_set_get__fn_apply': flow_set_get__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
