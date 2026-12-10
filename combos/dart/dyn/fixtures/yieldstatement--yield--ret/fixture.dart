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
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:14:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

Future<void> flow_yield_value__dynamic_call() async {
  p('fixture.dart:29:14 flow_yield_value__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:37:13 ctxDynFnE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:39:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_yield_value__dynamic_fn() async {
  p('fixture.dart:53:14 flow_yield_value__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:61:13 ctxApplyE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:63:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> flow_yield_value__fn_apply() async {
  p('fixture.dart:77:14 flow_yield_value__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyE, [ctxS]);
  sink(ctxR);
}

class CtxDynC {
  Future<int> m(int ctxSrc) async {
    p('fixture.dart:85:15 CtxDynC.m');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:87:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = gen(a);
    for (final x in ctxIt) {
      r = x;
    }
    return r;
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:102:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  final int ctxR = await ctxD.m(ctxS);
  sink(ctxR);
}

Future<int> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:110:13 ctxDynFnC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:112:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:126:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  final int ctxR = await ctxF(ctxS);
  sink(ctxR);
}

Future<int> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:134:13 ctxApplyC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:136:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:150:14 ctrl_1__fn_apply');
  final ctxS = source();
  final int ctxR = await Function.apply(ctxApplyC, [ctxS]);
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value__dynamic_call': flow_yield_value__dynamic_call, 'flow_yield_value__dynamic_fn': flow_yield_value__dynamic_fn, 'flow_yield_value__fn_apply': flow_yield_value__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply};
