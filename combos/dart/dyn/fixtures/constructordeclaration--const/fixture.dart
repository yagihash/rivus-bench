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
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:23:16 CtxDynE.m');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__dynamic_call(a).sum;
    sink(r);
  }
}

Future<void> flow_const_arg_getter__dynamic_call() async {
  p('fixture.dart:32:14 flow_const_arg_getter__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

class Kflow_const_arg_getter__dynamic_fn {
  final int a;
  final int b;
  const Kflow_const_arg_getter__dynamic_fn(this.a) : b = 0;

  int get sum {
    p('fixture.dart:44:11 Kflow_const_arg_getter__dynamic_fn.sum');
    return a + b;
  }
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:50:14 ctxDynFnE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__dynamic_fn(a).sum;
  sink(r);
}

Future<void> flow_const_arg_getter__dynamic_fn() async {
  p('fixture.dart:58:14 flow_const_arg_getter__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

class Kflow_const_arg_getter__fn_apply {
  final int a;
  final int b;
  const Kflow_const_arg_getter__fn_apply(this.a) : b = 0;

  int get sum {
    p('fixture.dart:70:11 Kflow_const_arg_getter__fn_apply.sum');
    return a + b;
  }
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:76:14 ctxApplyE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__fn_apply(a).sum;
  sink(r);
}

Future<void> flow_const_arg_getter__fn_apply() async {
  p('fixture.dart:84:14 flow_const_arg_getter__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class Kctrl_1__dynamic_call {
  final int a;
  final int b;
  const Kctrl_1__dynamic_call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:95:11 Kctrl_1__dynamic_call.sum');
    return a + b;
  }
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:102:16 CtxDynC.m');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__dynamic_call(a).sum;
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Kctrl_1__dynamic_fn {
  final int a;
  final int b;
  const Kctrl_1__dynamic_fn(this.a) : b = 0;

  int get sum {
    p('fixture.dart:123:11 Kctrl_1__dynamic_fn.sum');
    return a + b;
  }
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:129:14 ctxDynFnC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__dynamic_fn(a).sum;
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:137:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Kctrl_1__fn_apply {
  final int a;
  final int b;
  const Kctrl_1__fn_apply(this.a) : b = 0;

  int get sum {
    p('fixture.dart:149:11 Kctrl_1__fn_apply.sum');
    return a + b;
  }
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxApplyC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__fn_apply(a).sum;
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:163:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Kflow_const_arg_getter_string__dynamic_call {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__dynamic_call(this.a) : b = "";

  String get sum {
    p('fixture.dart:174:14 Kflow_const_arg_getter_string__dynamic_call.sum');
    return a + b;
  }
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:181:16 CtxDynSE.m');
    final a = ctxSrc;
    final u = "c20";
    final r = Kflow_const_arg_getter_string__dynamic_call(a).sum;
    sinkString(r);
  }
}

Future<void> flow_const_arg_getter_string__dynamic_call() async {
  p('fixture.dart:190:14 flow_const_arg_getter_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

class Kflow_const_arg_getter_string__dynamic_fn {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__dynamic_fn(this.a) : b = "";

  String get sum {
    p('fixture.dart:202:14 Kflow_const_arg_getter_string__dynamic_fn.sum');
    return a + b;
  }
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:208:14 ctxDynFnSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__dynamic_fn(a).sum;
  sinkString(r);
}

Future<void> flow_const_arg_getter_string__dynamic_fn() async {
  p('fixture.dart:216:14 flow_const_arg_getter_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

class Kflow_const_arg_getter_string__fn_apply {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__fn_apply(this.a) : b = "";

  String get sum {
    p('fixture.dart:228:14 Kflow_const_arg_getter_string__fn_apply.sum');
    return a + b;
  }
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:234:14 ctxApplySE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__fn_apply(a).sum;
  sinkString(r);
}

Future<void> flow_const_arg_getter_string__fn_apply() async {
  p('fixture.dart:242:14 flow_const_arg_getter_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class Kctrl_2__dynamic_call {
  final String a;
  final String b;
  const Kctrl_2__dynamic_call(this.a) : b = "";

  String get sum {
    p('fixture.dart:253:14 Kctrl_2__dynamic_call.sum');
    return a + b;
  }
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:260:16 CtxDynSC.m');
    final a = "c10";
    final u = ctxSrc;
    final r = Kctrl_2__dynamic_call(a).sum;
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:269:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Kctrl_2__dynamic_fn {
  final String a;
  final String b;
  const Kctrl_2__dynamic_fn(this.a) : b = "";

  String get sum {
    p('fixture.dart:281:14 Kctrl_2__dynamic_fn.sum');
    return a + b;
  }
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:287:14 ctxDynFnSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__dynamic_fn(a).sum;
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:295:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Kctrl_2__fn_apply {
  final String a;
  final String b;
  const Kctrl_2__fn_apply(this.a) : b = "";

  String get sum {
    p('fixture.dart:307:14 Kctrl_2__fn_apply.sum');
    return a + b;
  }
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:313:14 ctxApplySC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__fn_apply(a).sum;
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:321:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter__dynamic_call': flow_const_arg_getter__dynamic_call, 'flow_const_arg_getter__dynamic_fn': flow_const_arg_getter__dynamic_fn, 'flow_const_arg_getter__fn_apply': flow_const_arg_getter__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_const_arg_getter_string__dynamic_call': flow_const_arg_getter_string__dynamic_call, 'flow_const_arg_getter_string__dynamic_fn': flow_const_arg_getter_string__dynamic_fn, 'flow_const_arg_getter_string__fn_apply': flow_const_arg_getter_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
