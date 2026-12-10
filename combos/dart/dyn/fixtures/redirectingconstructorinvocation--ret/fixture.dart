import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rcflow_redirect_arg_field__dynamic_call {
  final int b;

  Rcflow_redirect_arg_field__dynamic_call(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__dynamic_call.named(int y) : b = y {
    p('fixture.dart:17:43 Rcflow_redirect_arg_field__dynamic_call.named');
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:23:15 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__dynamic_call(a).b;
    return r;
  }
}

Future<void> flow_redirect_arg_field__dynamic_call() async {
  p('fixture.dart:32:14 flow_redirect_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Rcflow_redirect_arg_field__dynamic_fn {
  final int b;

  Rcflow_redirect_arg_field__dynamic_fn(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__dynamic_fn.named(int y) : b = y {
    p('fixture.dart:46:41 Rcflow_redirect_arg_field__dynamic_fn.named');
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:51:13 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__dynamic_fn(a).b;
  return r;
}

Future<void> flow_redirect_arg_field__dynamic_fn() async {
  p('fixture.dart:59:14 flow_redirect_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Rcflow_redirect_arg_field__fn_apply {
  final int b;

  Rcflow_redirect_arg_field__fn_apply(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__fn_apply.named(int y) : b = y {
    p('fixture.dart:73:39 Rcflow_redirect_arg_field__fn_apply.named');
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:78:13 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__fn_apply(a).b;
  return r;
}

Future<void> flow_redirect_arg_field__fn_apply() async {
  p('fixture.dart:86:14 flow_redirect_arg_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Rcctrl_1__dynamic_call {
  final int b;

  Rcctrl_1__dynamic_call(int v)
      : this.named(v);

  Rcctrl_1__dynamic_call.named(int y) : b = y {
    p('fixture.dart:99:26 Rcctrl_1__dynamic_call.named');
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:105:15 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Rcctrl_1__dynamic_call(a).b;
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

class Rcctrl_1__dynamic_fn {
  final int b;

  Rcctrl_1__dynamic_fn(int v)
      : this.named(v);

  Rcctrl_1__dynamic_fn.named(int y) : b = y {
    p('fixture.dart:128:24 Rcctrl_1__dynamic_fn.named');
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:133:13 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__dynamic_fn(a).b;
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:141:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Rcctrl_1__fn_apply {
  final int b;

  Rcctrl_1__fn_apply(int v)
      : this.named(v);

  Rcctrl_1__fn_apply.named(int y) : b = y {
    p('fixture.dart:155:22 Rcctrl_1__fn_apply.named');
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:160:13 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__fn_apply(a).b;
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:168:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__dynamic_call': flow_redirect_arg_field__dynamic_call, 'flow_redirect_arg_field__dynamic_fn': flow_redirect_arg_field__dynamic_fn, 'flow_redirect_arg_field__fn_apply': flow_redirect_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
