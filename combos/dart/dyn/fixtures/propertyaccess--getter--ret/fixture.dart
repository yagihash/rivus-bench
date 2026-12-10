import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field__dynamic_call {
  final int _v;
  Gxflow_getter_field__dynamic_call(this._v);
  int get v {
    p('fixture.dart:14:11 Gxflow_getter_field__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:18:11 Gxflow_getter_field__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:25:15 CtxDynE.m');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__dynamic_call(a).v;
    final y = Gxflow_getter_field__dynamic_call(b).w;
    return x + y;
  }
}

Future<void> flow_getter_field__dynamic_call() async {
  p('fixture.dart:36:14 flow_getter_field__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__dynamic_fn {
  final int _v;
  Gxflow_getter_field__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:47:11 Gxflow_getter_field__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:51:11 Gxflow_getter_field__dynamic_fn.w');
    return _v + _v;
  }
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:57:13 ctxDynFnE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__dynamic_fn(a).v;
  final y = Gxflow_getter_field__dynamic_fn(b).w;
  return x + y;
}

Future<void> flow_getter_field__dynamic_fn() async {
  p('fixture.dart:67:14 flow_getter_field__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__fn_apply {
  final int _v;
  Gxflow_getter_field__fn_apply(this._v);
  int get v {
    p('fixture.dart:78:11 Gxflow_getter_field__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:82:11 Gxflow_getter_field__fn_apply.w');
    return _v + _v;
  }
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:88:13 ctxApplyE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__fn_apply(a).v;
  final y = Gxflow_getter_field__fn_apply(b).w;
  return x + y;
}

Future<void> flow_getter_field__fn_apply() async {
  p('fixture.dart:98:14 flow_getter_field__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class Gxctrl_1__dynamic_call {
  final int _v;
  Gxctrl_1__dynamic_call(this._v);
  int get v {
    p('fixture.dart:108:11 Gxctrl_1__dynamic_call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:112:11 Gxctrl_1__dynamic_call.w');
    return _v + _v;
  }
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:119:15 CtxDynC.m');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__dynamic_call(a).v;
    final y = Gxctrl_1__dynamic_call(b).w;
    return x + y;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:130:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

class Gxctrl_1__dynamic_fn {
  final int _v;
  Gxctrl_1__dynamic_fn(this._v);
  int get v {
    p('fixture.dart:141:11 Gxctrl_1__dynamic_fn.v');
    return _v;
  }
  int get w {
    p('fixture.dart:145:11 Gxctrl_1__dynamic_fn.w');
    return _v + _v;
  }
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:151:13 ctxDynFnC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__dynamic_fn(a).v;
  final y = Gxctrl_1__dynamic_fn(b).w;
  return x + y;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:161:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

class Gxctrl_1__fn_apply {
  final int _v;
  Gxctrl_1__fn_apply(this._v);
  int get v {
    p('fixture.dart:172:11 Gxctrl_1__fn_apply.v');
    return _v;
  }
  int get w {
    p('fixture.dart:176:11 Gxctrl_1__fn_apply.w');
    return _v + _v;
  }
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:182:13 ctxApplyC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__fn_apply(a).v;
  final y = Gxctrl_1__fn_apply(b).w;
  return x + y;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:192:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__dynamic_call': flow_getter_field__dynamic_call, 'flow_getter_field__dynamic_fn': flow_getter_field__dynamic_fn, 'flow_getter_field__fn_apply': flow_getter_field__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
