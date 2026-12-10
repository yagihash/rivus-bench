import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_patfield_second__dynamic_call {
  final int first;
  final int second;
  const Pairflow_patfield_second__dynamic_call(this.first, this.second);
}

class CtxDynI {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:18:16 CtxDynI.m');
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__dynamic_call(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__dynamic_call(second: var v)) {
      sink(v);
    }
  }
}

Future<void> flow_patfield_second__dynamic_call() async {
  p('fixture.dart:30:14 flow_patfield_second__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  await ctxD.m(ctxS);
}

class Pairflow_patfield_second__dynamic_fn {
  final int first;
  final int second;
  const Pairflow_patfield_second__dynamic_fn(this.first, this.second);
}

Future<void> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:43:14 ctxDynFnI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__dynamic_fn(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__dynamic_fn(second: var v)) {
    sink(v);
  }
}

Future<void> flow_patfield_second__dynamic_fn() async {
  p('fixture.dart:54:14 flow_patfield_second__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  await ctxF(ctxS);
}

class Pairflow_patfield_second__fn_apply {
  final int first;
  final int second;
  const Pairflow_patfield_second__fn_apply(this.first, this.second);
}

Future<void> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:67:14 ctxApplyI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__fn_apply(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__fn_apply(second: var v)) {
    sink(v);
  }
}

Future<void> flow_patfield_second__fn_apply() async {
  p('fixture.dart:78:14 flow_patfield_second__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyI, [ctxS]);
}

class Pairctrl_1__dynamic_call {
  final int first;
  final int second;
  const Pairctrl_1__dynamic_call(this.first, this.second);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:91:16 CtxDynC.m');
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__dynamic_call(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__dynamic_call(second: var v)) {
      sink(v);
    }
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:103:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

class Pairctrl_1__dynamic_fn {
  final int first;
  final int second;
  const Pairctrl_1__dynamic_fn(this.first, this.second);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:116:14 ctxDynFnC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__dynamic_fn(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__dynamic_fn(second: var v)) {
    sink(v);
  }
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:127:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

class Pairctrl_1__fn_apply {
  final int first;
  final int second;
  const Pairctrl_1__fn_apply(this.first, this.second);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:140:14 ctxApplyC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__fn_apply(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__fn_apply(second: var v)) {
    sink(v);
  }
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:151:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class Pairflow_patfield_second_string__dynamic_call {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__dynamic_call(this.first, this.second);
}

class CtxDynSI {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:164:16 CtxDynSI.m');
    final a = "c10";
    final b = ctxSrc;
    final pr = Pairflow_patfield_second_string__dynamic_call(a, b);
    final u = "c30";
    if (pr case Pairflow_patfield_second_string__dynamic_call(second: var v)) {
      sinkString(v);
    }
  }
}

Future<void> flow_patfield_second_string__dynamic_call() async {
  p('fixture.dart:176:14 flow_patfield_second_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSI();
  await ctxD.m(ctxS);
}

class Pairflow_patfield_second_string__dynamic_fn {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__dynamic_fn(this.first, this.second);
}

Future<void> ctxDynFnSI(String ctxSrc) async {
  p('fixture.dart:189:14 ctxDynFnSI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__dynamic_fn(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__dynamic_fn(second: var v)) {
    sinkString(v);
  }
}

Future<void> flow_patfield_second_string__dynamic_fn() async {
  p('fixture.dart:200:14 flow_patfield_second_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSI;
  await ctxF(ctxS);
}

class Pairflow_patfield_second_string__fn_apply {
  final String first;
  final String second;
  const Pairflow_patfield_second_string__fn_apply(this.first, this.second);
}

Future<void> ctxApplySI(String ctxSrc) async {
  p('fixture.dart:213:14 ctxApplySI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__fn_apply(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__fn_apply(second: var v)) {
    sinkString(v);
  }
}

Future<void> flow_patfield_second_string__fn_apply() async {
  p('fixture.dart:224:14 flow_patfield_second_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySI, [ctxS]);
}

class Pairctrl_2__dynamic_call {
  final String first;
  final String second;
  const Pairctrl_2__dynamic_call(this.first, this.second);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:237:16 CtxDynSC.m');
    final a = "c10";
    final b = "c20";
    final pr = Pairctrl_2__dynamic_call(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_2__dynamic_call(second: var v)) {
      sinkString(v);
    }
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:249:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

class Pairctrl_2__dynamic_fn {
  final String first;
  final String second;
  const Pairctrl_2__dynamic_fn(this.first, this.second);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:262:14 ctxDynFnSC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__dynamic_fn(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__dynamic_fn(second: var v)) {
    sinkString(v);
  }
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:273:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

class Pairctrl_2__fn_apply {
  final String first;
  final String second;
  const Pairctrl_2__fn_apply(this.first, this.second);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:286:14 ctxApplySC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__fn_apply(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__fn_apply(second: var v)) {
    sinkString(v);
  }
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:297:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second__dynamic_call': flow_patfield_second__dynamic_call, 'flow_patfield_second__dynamic_fn': flow_patfield_second__dynamic_fn, 'flow_patfield_second__fn_apply': flow_patfield_second__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_patfield_second_string__dynamic_call': flow_patfield_second_string__dynamic_call, 'flow_patfield_second_string__dynamic_fn': flow_patfield_second_string__dynamic_fn, 'flow_patfield_second_string__fn_apply': flow_patfield_second_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
