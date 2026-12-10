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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:34:15 CtxDynE.m');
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
    return x + y + z;
  }
}

Future<void> flow_prefixed_field__dynamic_call() async {
  p('fixture.dart:51:14 flow_prefixed_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxflow_prefixed_field__dynamic_fn {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:63:11 Fxflow_prefixed_field__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:67:7 Fxflow_prefixed_field__dynamic_fn.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:71:18 Fxflow_prefixed_field__dynamic_fn.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:75:14 Fxflow_prefixed_field__dynamic_fn.s');
    _s = x;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:81:13 ctxDynFnE');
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
  return x + y + z;
}

Future<void> flow_prefixed_field__dynamic_fn() async {
  p('fixture.dart:97:14 flow_prefixed_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxflow_prefixed_field__fn_apply {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:109:11 Fxflow_prefixed_field__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:113:7 Fxflow_prefixed_field__fn_apply.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:117:18 Fxflow_prefixed_field__fn_apply.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:121:14 Fxflow_prefixed_field__fn_apply.s');
    _s = x;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:127:13 ctxApplyE');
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
  return x + y + z;
}

Future<void> flow_prefixed_field__fn_apply() async {
  p('fixture.dart:143:14 flow_prefixed_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Fxctrl_1__dynamic_call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:154:11 Fxctrl_1__dynamic_call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:158:7 Fxctrl_1__dynamic_call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:162:18 Fxctrl_1__dynamic_call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:166:14 Fxctrl_1__dynamic_call.s');
    _s = x;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:173:15 CtxDynC.m');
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
    return x + y + z;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:190:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fxctrl_1__dynamic_fn {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:202:11 Fxctrl_1__dynamic_fn.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:206:7 Fxctrl_1__dynamic_fn.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:210:18 Fxctrl_1__dynamic_fn.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:214:14 Fxctrl_1__dynamic_fn.s');
    _s = x;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:220:13 ctxDynFnC');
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
  return x + y + z;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:236:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fxctrl_1__fn_apply {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:248:11 Fxctrl_1__fn_apply.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:252:7 Fxctrl_1__fn_apply.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:256:18 Fxctrl_1__fn_apply.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:260:14 Fxctrl_1__fn_apply.s');
    _s = x;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:266:13 ctxApplyC');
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
  return x + y + z;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:282:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__dynamic_call': flow_prefixed_field__dynamic_call, 'flow_prefixed_field__dynamic_fn': flow_prefixed_field__dynamic_fn, 'flow_prefixed_field__fn_apply': flow_prefixed_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
