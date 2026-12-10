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
    final c = 40;
    final u = 50;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

Future<void> flow_catch_int__dynamic_call() async {
  p('fixture.dart:33:14 flow_catch_int__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:41:13 ctxDynFnE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> flow_catch_int__dynamic_fn() async {
  p('fixture.dart:61:14 flow_catch_int__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:69:13 ctxApplyE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> flow_catch_int__fn_apply() async {
  p('fixture.dart:89:14 flow_catch_int__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:97:15 CtxDynI.m');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    try {
      if (c >= 0 && d()) {
        throw 30;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

Future<void> flow_catch_cond__dynamic_call() async {
  p('fixture.dart:118:14 flow_catch_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:126:13 ctxDynFnI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> flow_catch_cond__dynamic_fn() async {
  p('fixture.dart:146:14 flow_catch_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:154:13 ctxApplyI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> flow_catch_cond__fn_apply() async {
  p('fixture.dart:174:14 flow_catch_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:182:15 CtxDynC.m');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 30;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:203:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:211:13 ctxDynFnC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:231:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:239:13 ctxApplyC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:259:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_int__dynamic_call': flow_catch_int__dynamic_call, 'flow_catch_int__dynamic_fn': flow_catch_int__dynamic_fn, 'flow_catch_int__fn_apply': flow_catch_int__fn_apply, 'flow_catch_cond__dynamic_call': flow_catch_cond__dynamic_call, 'flow_catch_cond__dynamic_fn': flow_catch_cond__dynamic_fn, 'flow_catch_cond__fn_apply': flow_catch_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
