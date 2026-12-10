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
      assert(c >= 0 && d(), ctxSrc);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    return x;
  }
}

Future<void> flow_assert_message__dynamic_call() async {
  p('fixture.dart:26:14 flow_assert_message__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:34:13 ctxDynFnE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}

Future<void> flow_assert_message__dynamic_fn() async {
  p('fixture.dart:47:14 flow_assert_message__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxApplyE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}

Future<void> flow_assert_message__fn_apply() async {
  p('fixture.dart:68:14 flow_assert_message__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynI {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:76:15 CtxDynI.m');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      assert(c >= 0 && d(), 20);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    return x;
  }
}

Future<void> flow_assert_cond__dynamic_call() async {
  p('fixture.dart:90:14 flow_assert_cond__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynI();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnI(int ctxSrc) async {
  p('fixture.dart:98:13 ctxDynFnI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}

Future<void> flow_assert_cond__dynamic_fn() async {
  p('fixture.dart:111:14 flow_assert_cond__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnI;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyI(int ctxSrc) async {
  p('fixture.dart:119:13 ctxApplyI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}

Future<void> flow_assert_cond__fn_apply() async {
  p('fixture.dart:132:14 flow_assert_cond__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyI, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:140:15 CtxDynC.m');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      assert(c >= 0 && d(), 20);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    return x;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:154:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:162:13 ctxDynFnC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:175:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:183:13 ctxApplyC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:196:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_assert_message__dynamic_call': flow_assert_message__dynamic_call, 'flow_assert_message__dynamic_fn': flow_assert_message__dynamic_fn, 'flow_assert_message__fn_apply': flow_assert_message__fn_apply, 'flow_assert_cond__dynamic_call': flow_assert_cond__dynamic_call, 'flow_assert_cond__dynamic_fn': flow_assert_cond__dynamic_fn, 'flow_assert_cond__fn_apply': flow_assert_cond__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
