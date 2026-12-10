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
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:18:15 CtxDynI.m');
    var ctxRes = 0;
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__dynamic_call(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__dynamic_call(second: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

Future<void> flow_patfield_second__dynamic_call() async {
  p('fixture.dart:32:14 flow_patfield_second__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Pairflow_patfield_second__dynamic_fn {
  final int first;
  final int second;
  const Pairflow_patfield_second__dynamic_fn(this.first, this.second);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:46:13 ctxDynFnI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__dynamic_fn(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__dynamic_fn(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_patfield_second__dynamic_fn() async {
  p('fixture.dart:59:14 flow_patfield_second__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Pairflow_patfield_second__fn_apply {
  final int first;
  final int second;
  const Pairflow_patfield_second__fn_apply(this.first, this.second);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:73:13 ctxApplyI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__fn_apply(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__fn_apply(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_patfield_second__fn_apply() async {
  p('fixture.dart:86:14 flow_patfield_second__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class Pairctrl_1__dynamic_call {
  final int first;
  final int second;
  const Pairctrl_1__dynamic_call(this.first, this.second);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:100:15 CtxDynC.m');
    var ctxRes = 0;
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__dynamic_call(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__dynamic_call(second: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:114:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Pairctrl_1__dynamic_fn {
  final int first;
  final int second;
  const Pairctrl_1__dynamic_fn(this.first, this.second);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:128:13 ctxDynFnC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__dynamic_fn(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__dynamic_fn(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:141:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Pairctrl_1__fn_apply {
  final int first;
  final int second;
  const Pairctrl_1__fn_apply(this.first, this.second);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:155:13 ctxApplyC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__fn_apply(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__fn_apply(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:168:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second__dynamic_call': flow_patfield_second__dynamic_call, 'flow_patfield_second__dynamic_fn': flow_patfield_second__dynamic_fn, 'flow_patfield_second__fn_apply': flow_patfield_second__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
