import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Sbflow_super_call_arg_field__dynamic_call {
  final int a;

  Sbflow_super_call_arg_field__dynamic_call(this.a) {
    p('fixture.dart:14:3 Sbflow_super_call_arg_field__dynamic_call');
  }
}

class Sdflow_super_call_arg_field__dynamic_call extends Sbflow_super_call_arg_field__dynamic_call {
  Sdflow_super_call_arg_field__dynamic_call(int v)
      : super(v);
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:25:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__dynamic_call(a).a;
    return r;
  }
}

Future<void> flow_super_call_arg_field__dynamic_call() async {
  p('fixture.dart:34:14 flow_super_call_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Sbflow_super_call_arg_field__dynamic_fn {
  final int a;

  Sbflow_super_call_arg_field__dynamic_fn(this.a) {
    p('fixture.dart:45:3 Sbflow_super_call_arg_field__dynamic_fn');
  }
}

class Sdflow_super_call_arg_field__dynamic_fn extends Sbflow_super_call_arg_field__dynamic_fn {
  Sdflow_super_call_arg_field__dynamic_fn(int v)
      : super(v);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__dynamic_fn(a).a;
  return r;
}

Future<void> flow_super_call_arg_field__dynamic_fn() async {
  p('fixture.dart:63:14 flow_super_call_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Sbflow_super_call_arg_field__fn_apply {
  final int a;

  Sbflow_super_call_arg_field__fn_apply(this.a) {
    p('fixture.dart:74:3 Sbflow_super_call_arg_field__fn_apply');
  }
}

class Sdflow_super_call_arg_field__fn_apply extends Sbflow_super_call_arg_field__fn_apply {
  Sdflow_super_call_arg_field__fn_apply(int v)
      : super(v);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:84:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__fn_apply(a).a;
  return r;
}

Future<void> flow_super_call_arg_field__fn_apply() async {
  p('fixture.dart:92:14 flow_super_call_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Sbctrl_1__dynamic_call {
  final int a;

  Sbctrl_1__dynamic_call(this.a) {
    p('fixture.dart:102:3 Sbctrl_1__dynamic_call');
  }
}

class Sdctrl_1__dynamic_call extends Sbctrl_1__dynamic_call {
  Sdctrl_1__dynamic_call(int v)
      : super(v);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:113:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__dynamic_call(a).a;
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:122:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Sbctrl_1__dynamic_fn {
  final int a;

  Sbctrl_1__dynamic_fn(this.a) {
    p('fixture.dart:133:3 Sbctrl_1__dynamic_fn');
  }
}

class Sdctrl_1__dynamic_fn extends Sbctrl_1__dynamic_fn {
  Sdctrl_1__dynamic_fn(int v)
      : super(v);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:143:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__dynamic_fn(a).a;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:151:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Sbctrl_1__fn_apply {
  final int a;

  Sbctrl_1__fn_apply(this.a) {
    p('fixture.dart:162:3 Sbctrl_1__fn_apply');
  }
}

class Sdctrl_1__fn_apply extends Sbctrl_1__fn_apply {
  Sdctrl_1__fn_apply(int v)
      : super(v);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:172:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__fn_apply(a).a;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:180:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field__dynamic_call': flow_super_call_arg_field__dynamic_call, 'flow_super_call_arg_field__dynamic_fn': flow_super_call_arg_field__dynamic_fn, 'flow_super_call_arg_field__fn_apply': flow_super_call_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
