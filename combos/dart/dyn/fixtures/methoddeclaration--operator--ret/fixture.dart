import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__dynamic_call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:13:16 Opflow_operator_receiver_field__dynamic_call.+');
    return n + o;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:20:15 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__dynamic_call();
    o.n = a;
    final r = o + b;
    return r;
  }
}

Future<void> flow_operator_receiver_field__dynamic_call() async {
  p('fixture.dart:32:14 flow_operator_receiver_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Opflow_operator_receiver_field__dynamic_fn {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:42:16 Opflow_operator_receiver_field__dynamic_fn.+');
    return n + o;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:48:13 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__dynamic_fn();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> flow_operator_receiver_field__dynamic_fn() async {
  p('fixture.dart:59:14 flow_operator_receiver_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Opflow_operator_receiver_field__fn_apply {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:69:16 Opflow_operator_receiver_field__fn_apply.+');
    return n + o;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:75:13 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__fn_apply();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> flow_operator_receiver_field__fn_apply() async {
  p('fixture.dart:86:14 flow_operator_receiver_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Opctrl_1__dynamic_call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:95:16 Opctrl_1__dynamic_call.+');
    return n + o;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:102:15 CtxDynC.m');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__dynamic_call();
    o.n = a;
    final r = o + b;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:114:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Opctrl_1__dynamic_fn {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:124:16 Opctrl_1__dynamic_fn.+');
    return n + o;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:130:13 ctxDynFnC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__dynamic_fn();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:141:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Opctrl_1__fn_apply {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:151:16 Opctrl_1__fn_apply.+');
    return n + o;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:157:13 ctxApplyC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__fn_apply();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:168:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__dynamic_call': flow_operator_receiver_field__dynamic_call, 'flow_operator_receiver_field__dynamic_fn': flow_operator_receiver_field__dynamic_fn, 'flow_operator_receiver_field__fn_apply': flow_operator_receiver_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
