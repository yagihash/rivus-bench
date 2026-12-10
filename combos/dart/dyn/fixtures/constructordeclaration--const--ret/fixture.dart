import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Kflow_const_arg_getter__dynamic_call {
  final int a;
  final int b;
  const Kflow_const_arg_getter__dynamic_call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:16:11 Kflow_const_arg_getter__dynamic_call.sum');
    return a + b;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:23:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__dynamic_call(a).sum;
    return r;
  }
}

Future<void> flow_const_arg_getter__dynamic_call() async {
  p('fixture.dart:32:14 flow_const_arg_getter__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Kflow_const_arg_getter__dynamic_fn {
  final int a;
  final int b;
  const Kflow_const_arg_getter__dynamic_fn(this.a) : b = 0;

  int get sum {
    p('fixture.dart:45:11 Kflow_const_arg_getter__dynamic_fn.sum');
    return a + b;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:51:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__dynamic_fn(a).sum;
  return r;
}

Future<void> flow_const_arg_getter__dynamic_fn() async {
  p('fixture.dart:59:14 flow_const_arg_getter__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Kflow_const_arg_getter__fn_apply {
  final int a;
  final int b;
  const Kflow_const_arg_getter__fn_apply(this.a) : b = 0;

  int get sum {
    p('fixture.dart:72:11 Kflow_const_arg_getter__fn_apply.sum');
    return a + b;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:78:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__fn_apply(a).sum;
  return r;
}

Future<void> flow_const_arg_getter__fn_apply() async {
  p('fixture.dart:86:14 flow_const_arg_getter__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Kctrl_1__dynamic_call {
  final int a;
  final int b;
  const Kctrl_1__dynamic_call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:98:11 Kctrl_1__dynamic_call.sum');
    return a + b;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:105:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__dynamic_call(a).sum;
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

class Kctrl_1__dynamic_fn {
  final int a;
  final int b;
  const Kctrl_1__dynamic_fn(this.a) : b = 0;

  int get sum {
    p('fixture.dart:127:11 Kctrl_1__dynamic_fn.sum');
    return a + b;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:133:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__dynamic_fn(a).sum;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:141:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Kctrl_1__fn_apply {
  final int a;
  final int b;
  const Kctrl_1__fn_apply(this.a) : b = 0;

  int get sum {
    p('fixture.dart:154:11 Kctrl_1__fn_apply.sum');
    return a + b;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:160:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__fn_apply(a).sum;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:168:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter__dynamic_call': flow_const_arg_getter__dynamic_call, 'flow_const_arg_getter__dynamic_fn': flow_const_arg_getter__dynamic_fn, 'flow_const_arg_getter__fn_apply': flow_const_arg_getter__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
