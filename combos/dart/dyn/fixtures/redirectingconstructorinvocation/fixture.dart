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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:23:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__dynamic_call(a).b;
    sink(r);
  }
}

Future<void> flow_redirect_arg_field__dynamic_call() async {
  p('fixture.dart:32:14 flow_redirect_arg_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Rcflow_redirect_arg_field__dynamic_fn {
  final int b;

  Rcflow_redirect_arg_field__dynamic_fn(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__dynamic_fn.named(int y) : b = y {
    p('fixture.dart:45:41 Rcflow_redirect_arg_field__dynamic_fn.named');
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:50:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__dynamic_fn(a).b;
  sink(r);
}

Future<void> flow_redirect_arg_field__dynamic_fn() async {
  p('fixture.dart:58:14 flow_redirect_arg_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Rcflow_redirect_arg_field__fn_apply {
  final int b;

  Rcflow_redirect_arg_field__fn_apply(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__fn_apply.named(int y) : b = y {
    p('fixture.dart:71:39 Rcflow_redirect_arg_field__fn_apply.named');
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:76:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__fn_apply(a).b;
  sink(r);
}

Future<void> flow_redirect_arg_field__fn_apply() async {
  p('fixture.dart:84:14 flow_redirect_arg_field__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Rcctrl_1__dynamic_call {
  final int b;

  Rcctrl_1__dynamic_call(int v)
      : this.named(v);

  Rcctrl_1__dynamic_call.named(int y) : b = y {
    p('fixture.dart:96:26 Rcctrl_1__dynamic_call.named');
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:102:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Rcctrl_1__dynamic_call(a).b;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Rcctrl_1__dynamic_fn {
  final int b;

  Rcctrl_1__dynamic_fn(int v)
      : this.named(v);

  Rcctrl_1__dynamic_fn.named(int y) : b = y {
    p('fixture.dart:124:24 Rcctrl_1__dynamic_fn.named');
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:129:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__dynamic_fn(a).b;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:137:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Rcctrl_1__fn_apply {
  final int b;

  Rcctrl_1__fn_apply(int v)
      : this.named(v);

  Rcctrl_1__fn_apply.named(int y) : b = y {
    p('fixture.dart:150:22 Rcctrl_1__fn_apply.named');
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__fn_apply(a).b;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:163:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Rcflow_redirect_arg_field_string__dynamic_call {
  final String b;

  Rcflow_redirect_arg_field_string__dynamic_call(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__dynamic_call.named(String y) : b = y {
    p('fixture.dart:175:50 Rcflow_redirect_arg_field_string__dynamic_call.named');
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:181:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Rcflow_redirect_arg_field_string__dynamic_call(a).b;
    sinkString(r);
  }
}

Future<void> flow_redirect_arg_field_string__dynamic_call() async {
  p('fixture.dart:190:14 flow_redirect_arg_field_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Rcflow_redirect_arg_field_string__dynamic_fn {
  final String b;

  Rcflow_redirect_arg_field_string__dynamic_fn(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__dynamic_fn.named(String y) : b = y {
    p('fixture.dart:203:48 Rcflow_redirect_arg_field_string__dynamic_fn.named');
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:208:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rcflow_redirect_arg_field_string__dynamic_fn(a).b;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__dynamic_fn() async {
  p('fixture.dart:216:14 flow_redirect_arg_field_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Rcflow_redirect_arg_field_string__fn_apply {
  final String b;

  Rcflow_redirect_arg_field_string__fn_apply(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__fn_apply.named(String y) : b = y {
    p('fixture.dart:229:46 Rcflow_redirect_arg_field_string__fn_apply.named');
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:234:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rcflow_redirect_arg_field_string__fn_apply(a).b;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__fn_apply() async {
  p('fixture.dart:242:14 flow_redirect_arg_field_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Rcctrl_2__dynamic_call {
  final String b;

  Rcctrl_2__dynamic_call(String v)
      : this.named(v);

  Rcctrl_2__dynamic_call.named(String y) : b = y {
    p('fixture.dart:254:26 Rcctrl_2__dynamic_call.named');
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:260:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Rcctrl_2__dynamic_call(a).b;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:269:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Rcctrl_2__dynamic_fn {
  final String b;

  Rcctrl_2__dynamic_fn(String v)
      : this.named(v);

  Rcctrl_2__dynamic_fn.named(String y) : b = y {
    p('fixture.dart:282:24 Rcctrl_2__dynamic_fn.named');
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:287:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rcctrl_2__dynamic_fn(a).b;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:295:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Rcctrl_2__fn_apply {
  final String b;

  Rcctrl_2__fn_apply(String v)
      : this.named(v);

  Rcctrl_2__fn_apply.named(String y) : b = y {
    p('fixture.dart:308:22 Rcctrl_2__fn_apply.named');
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:313:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rcctrl_2__fn_apply(a).b;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:321:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__dynamic_call': flow_redirect_arg_field__dynamic_call, 'flow_redirect_arg_field__dynamic_fn': flow_redirect_arg_field__dynamic_fn, 'flow_redirect_arg_field__fn_apply': flow_redirect_arg_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_redirect_arg_field_string__dynamic_call': flow_redirect_arg_field_string__dynamic_call, 'flow_redirect_arg_field_string__dynamic_fn': flow_redirect_arg_field_string__dynamic_fn, 'flow_redirect_arg_field_string__fn_apply': flow_redirect_arg_field_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
