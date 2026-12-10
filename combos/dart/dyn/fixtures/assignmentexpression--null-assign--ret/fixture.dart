import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept__dynamic_call {
  int? _n;
  int? get n {
    p('fixture.dart:13:12 Fnflow_kept__dynamic_call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:17:7 Fnflow_kept__dynamic_call.n');
    _n = x;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:24:15 CtxDynE.m');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__dynamic_call();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

Future<void> flow_kept__dynamic_call() async {
  p('fixture.dart:38:14 flow_kept__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fnflow_kept__dynamic_fn {
  int? _n;
  int? get n {
    p('fixture.dart:48:12 Fnflow_kept__dynamic_fn.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:52:7 Fnflow_kept__dynamic_fn.n');
    _n = x;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:58:13 ctxDynFnE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__dynamic_fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_kept__dynamic_fn() async {
  p('fixture.dart:71:14 flow_kept__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fnflow_kept__fn_apply {
  int? _n;
  int? get n {
    p('fixture.dart:81:12 Fnflow_kept__fn_apply.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:85:7 Fnflow_kept__fn_apply.n');
    _n = x;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:91:13 ctxApplyE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__fn_apply();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_kept__fn_apply() async {
  p('fixture.dart:104:14 flow_kept__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Fnflow_cond__dynamic_call {
  int? _n;
  int? get n {
    p('fixture.dart:113:12 Fnflow_cond__dynamic_call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:117:7 Fnflow_cond__dynamic_call.n');
    _n = x;
  }
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:124:15 CtxDynI.m');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__dynamic_call();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

Future<void> flow_cond__dynamic_call() async {
  p('fixture.dart:138:14 flow_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fnflow_cond__dynamic_fn {
  int? _n;
  int? get n {
    p('fixture.dart:148:12 Fnflow_cond__dynamic_fn.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:152:7 Fnflow_cond__dynamic_fn.n');
    _n = x;
  }
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:158:13 ctxDynFnI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__dynamic_fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_cond__dynamic_fn() async {
  p('fixture.dart:171:14 flow_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fnflow_cond__fn_apply {
  int? _n;
  int? get n {
    p('fixture.dart:181:12 Fnflow_cond__fn_apply.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:185:7 Fnflow_cond__fn_apply.n');
    _n = x;
  }
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:191:13 ctxApplyI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__fn_apply();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> flow_cond__fn_apply() async {
  p('fixture.dart:204:14 flow_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class Fnctrl_1__dynamic_call {
  int? _n;
  int? get n {
    p('fixture.dart:213:12 Fnctrl_1__dynamic_call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:217:7 Fnctrl_1__dynamic_call.n');
    _n = x;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:224:15 CtxDynC.m');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__dynamic_call();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:238:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Fnctrl_1__dynamic_fn {
  int? _n;
  int? get n {
    p('fixture.dart:248:12 Fnctrl_1__dynamic_fn.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:252:7 Fnctrl_1__dynamic_fn.n');
    _n = x;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:258:13 ctxDynFnC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__dynamic_fn();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:271:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Fnctrl_1__fn_apply {
  int? _n;
  int? get n {
    p('fixture.dart:281:12 Fnctrl_1__fn_apply.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:285:7 Fnctrl_1__fn_apply.n');
    _n = x;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:291:13 ctxApplyC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__fn_apply();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:304:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept__dynamic_call': flow_kept__dynamic_call, 'flow_kept__dynamic_fn': flow_kept__dynamic_fn, 'flow_kept__fn_apply': flow_kept__fn_apply, 'flow_cond__dynamic_call': flow_cond__dynamic_call, 'flow_cond__dynamic_fn': flow_cond__dynamic_fn, 'flow_cond__fn_apply': flow_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
