import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:12:15 CtxDynE.m');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

Future<void> flow_thrown_param__dynamic_call() async {
  p('fixture.dart:28:14 flow_thrown_param__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:36:13 ctxDynFnE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> flow_thrown_param__dynamic_fn() async {
  p('fixture.dart:51:14 flow_thrown_param__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxApplyE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> flow_thrown_param__fn_apply() async {
  p('fixture.dart:74:14 flow_thrown_param__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:82:15 CtxDynI.m');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

Future<void> flow_thrown_cond__dynamic_call() async {
  p('fixture.dart:98:14 flow_thrown_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:106:13 ctxDynFnI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> flow_thrown_cond__dynamic_fn() async {
  p('fixture.dart:121:14 flow_thrown_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:129:13 ctxApplyI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> flow_thrown_cond__fn_apply() async {
  p('fixture.dart:144:14 flow_thrown_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:152:15 CtxDynC.m');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:168:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:176:13 ctxDynFnC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:191:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:199:13 ctxApplyC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:214:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__dynamic_call': flow_thrown_param__dynamic_call, 'flow_thrown_param__dynamic_fn': flow_thrown_param__dynamic_fn, 'flow_thrown_param__fn_apply': flow_thrown_param__fn_apply, 'flow_thrown_cond__dynamic_call': flow_thrown_cond__dynamic_call, 'flow_thrown_cond__dynamic_fn': flow_thrown_cond__dynamic_fn, 'flow_thrown_cond__fn_apply': flow_thrown_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
