import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Stflow_setter_arg_field__dynamic_call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:13:7 Stflow_setter_arg_field__dynamic_call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:17:11 Stflow_setter_arg_field__dynamic_call.s');
    return _s;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:24:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__dynamic_call();
    o.s = a;
    final r = o.s;
    return r;
  }
}

Future<void> flow_setter_arg_field__dynamic_call() async {
  p('fixture.dart:35:14 flow_setter_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Stflow_setter_arg_field__dynamic_fn {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:45:7 Stflow_setter_arg_field__dynamic_fn.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:49:11 Stflow_setter_arg_field__dynamic_fn.s');
    return _s;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__dynamic_fn();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> flow_setter_arg_field__dynamic_fn() async {
  p('fixture.dart:65:14 flow_setter_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Stflow_setter_arg_field__fn_apply {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:75:7 Stflow_setter_arg_field__fn_apply.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:79:11 Stflow_setter_arg_field__fn_apply.s');
    return _s;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:85:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__fn_apply();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> flow_setter_arg_field__fn_apply() async {
  p('fixture.dart:95:14 flow_setter_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Stctrl_1__dynamic_call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:104:7 Stctrl_1__dynamic_call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:108:11 Stctrl_1__dynamic_call.s');
    return _s;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:115:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__dynamic_call();
    o.s = a;
    final r = o.s;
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

class Stctrl_1__dynamic_fn {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:136:7 Stctrl_1__dynamic_fn.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:140:11 Stctrl_1__dynamic_fn.s');
    return _s;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:146:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__dynamic_fn();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:156:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Stctrl_1__fn_apply {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:166:7 Stctrl_1__fn_apply.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:170:11 Stctrl_1__fn_apply.s');
    return _s;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:176:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__fn_apply();
  o.s = a;
  final r = o.s;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:186:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg_field__dynamic_call': flow_setter_arg_field__dynamic_call, 'flow_setter_arg_field__dynamic_fn': flow_setter_arg_field__dynamic_fn, 'flow_setter_arg_field__fn_apply': flow_setter_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
