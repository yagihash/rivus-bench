import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class CtxDynE {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:12:16 CtxDynE.m');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:14:19 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in gen(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> flow_yield_value__dynamic_call() async {
  p('fixture.dart:28:14 flow_yield_value__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxDynFnE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:37:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_value__dynamic_fn() async {
  p('fixture.dart:50:14 flow_yield_value__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:57:14 ctxApplyE');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:59:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_value__fn_apply() async {
  p('fixture.dart:72:14 flow_yield_value__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:79:16 CtxDynC.m');
    Iterable<int> gen(int v) sync* {
      p('fixture.dart:81:19 gen');
      yield v;
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in gen(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:95:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:102:14 ctxDynFnC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:104:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:117:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxApplyC');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:126:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:139:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:146:16 CtxDynSE.m');
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:148:22 gen');
      yield v;
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    for (final x in gen(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> flow_yield_value_string__dynamic_call() async {
  p('fixture.dart:162:14 flow_yield_value_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:169:14 ctxDynFnSE');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:171:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in gen(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_value_string__dynamic_fn() async {
  p('fixture.dart:184:14 flow_yield_value_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:191:14 ctxApplySE');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:193:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in gen(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_value_string__fn_apply() async {
  p('fixture.dart:206:14 flow_yield_value_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:213:16 CtxDynSC.m');
    Iterable<String> gen(String v) sync* {
      p('fixture.dart:215:22 gen');
      yield v;
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    for (final x in gen(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:229:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:236:14 ctxDynFnSC');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:238:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in gen(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:251:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:258:14 ctxApplySC');
  Iterable<String> gen(String v) sync* {
    p('fixture.dart:260:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in gen(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:273:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value__dynamic_call': flow_yield_value__dynamic_call, 'flow_yield_value__dynamic_fn': flow_yield_value__dynamic_fn, 'flow_yield_value__fn_apply': flow_yield_value__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_yield_value_string__dynamic_call': flow_yield_value_string__dynamic_call, 'flow_yield_value_string__dynamic_fn': flow_yield_value_string__dynamic_fn, 'flow_yield_value_string__fn_apply': flow_yield_value_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
