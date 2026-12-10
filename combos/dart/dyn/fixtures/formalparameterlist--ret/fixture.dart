import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int mixflow_list_positional__dynamic_call(int x, {int q = -5}) {
  p('fixture.dart:11:5 mixflow_list_positional__dynamic_call');
  return x + q;
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:17:15 CtxDynE.m');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__dynamic_call(a, q: b);
    return r;
  }
}

Future<void> flow_list_positional__dynamic_call() async {
  p('fixture.dart:27:14 flow_list_positional__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int mixflow_list_positional__dynamic_fn(int x, {int q = -5}) {
  p('fixture.dart:35:5 mixflow_list_positional__dynamic_fn');
  return x + q;
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:40:13 ctxDynFnE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__dynamic_fn(a, q: b);
  return r;
}

Future<void> flow_list_positional__dynamic_fn() async {
  p('fixture.dart:49:14 flow_list_positional__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int mixflow_list_positional__fn_apply(int x, {int q = -5}) {
  p('fixture.dart:57:5 mixflow_list_positional__fn_apply');
  return x + q;
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxApplyE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__fn_apply(a, q: b);
  return r;
}

Future<void> flow_list_positional__fn_apply() async {
  p('fixture.dart:71:14 flow_list_positional__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

int mixctrl_1__dynamic_call(int x, {int q = -5}) {
  p('fixture.dart:78:5 mixctrl_1__dynamic_call');
  return x + q;
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:84:15 CtxDynC.m');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__dynamic_call(a, q: b);
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:94:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

int mixctrl_1__dynamic_fn(int x, {int q = -5}) {
  p('fixture.dart:102:5 mixctrl_1__dynamic_fn');
  return x + q;
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:107:13 ctxDynFnC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__dynamic_fn(a, q: b);
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:116:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

int mixctrl_1__fn_apply(int x, {int q = -5}) {
  p('fixture.dart:124:5 mixctrl_1__fn_apply');
  return x + q;
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:129:13 ctxApplyC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__fn_apply(a, q: b);
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:138:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional__dynamic_call': flow_list_positional__dynamic_call, 'flow_list_positional__dynamic_fn': flow_list_positional__dynamic_fn, 'flow_list_positional__fn_apply': flow_list_positional__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
