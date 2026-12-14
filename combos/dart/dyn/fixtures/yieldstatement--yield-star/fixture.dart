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
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:14:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:18:19 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> flow_yield_star_value__dynamic_call() async {
  p('fixture.dart:32:14 flow_yield_star_value__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:39:14 ctxDynFnE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:41:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:45:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__dynamic_fn() async {
  p('fixture.dart:58:14 flow_yield_star_value__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:65:14 ctxApplyE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:67:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:71:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__fn_apply() async {
  p('fixture.dart:84:14 flow_yield_star_value__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:91:16 CtxDynC.m');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:93:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:97:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    for (final x in outer(a)) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:111:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:118:14 ctxDynFnC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:120:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:124:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:137:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:144:14 ctxApplyC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:146:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:150:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:163:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:170:16 CtxDynSE.m');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:172:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:176:22 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    for (final x in outer(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> flow_yield_star_value_string__dynamic_call() async {
  p('fixture.dart:190:14 flow_yield_star_value_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:197:14 ctxDynFnSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:199:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:203:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__dynamic_fn() async {
  p('fixture.dart:216:14 flow_yield_star_value_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:223:14 ctxApplySE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:225:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:229:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__fn_apply() async {
  p('fixture.dart:242:14 flow_yield_star_value_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:249:16 CtxDynSC.m');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:251:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:255:22 outer');
      yield* inner(v);
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    for (final x in outer(a)) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:269:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxDynFnSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:278:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:282:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:295:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:302:14 ctxApplySC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:304:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:308:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in outer(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:321:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__dynamic_call': flow_yield_star_value__dynamic_call, 'flow_yield_star_value__dynamic_fn': flow_yield_star_value__dynamic_fn, 'flow_yield_star_value__fn_apply': flow_yield_star_value__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_yield_star_value_string__dynamic_call': flow_yield_star_value_string__dynamic_call, 'flow_yield_star_value_string__dynamic_fn': flow_yield_star_value_string__dynamic_fn, 'flow_yield_star_value_string__fn_apply': flow_yield_star_value_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
