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
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Future<void> flow_yield_star_value__dynamic_call() async {
  p('fixture.dart:33:14 flow_yield_star_value__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxDynFnE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:42:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:46:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__dynamic_fn() async {
  p('fixture.dart:60:14 flow_yield_star_value__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnE;
  await ctxF(ctxS);
}

Future<void> ctxApplyE(int ctxSrc) async {
  p('fixture.dart:67:14 ctxApplyE');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:69:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:73:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> flow_yield_star_value__fn_apply() async {
  p('fixture.dart:87:14 flow_yield_star_value__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyE, [ctxS]);
}

class CtxDynC {
  Future<void> m(int ctxSrc) async {
    p('fixture.dart:94:16 CtxDynC.m');
    Iterable<int> inner(int v) sync* {
      p('fixture.dart:96:19 inner');
      yield v;
    }
    Iterable<int> outer(int v) sync* {
      p('fixture.dart:100:19 outer');
      yield* inner(v);
    }
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    final Iterable<int> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctrl_1__dynamic_call() async {
  p('fixture.dart:115:14 ctrl_1__dynamic_call');
  final ctxS = source();
  dynamic ctxD = CtxDynC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnC(int ctxSrc) async {
  p('fixture.dart:122:14 ctxDynFnC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:124:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:128:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__dynamic_fn() async {
  p('fixture.dart:142:14 ctrl_1__dynamic_fn');
  final ctxS = source();
  dynamic ctxF = ctxDynFnC;
  await ctxF(ctxS);
}

Future<void> ctxApplyC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxApplyC');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:151:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:155:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__fn_apply() async {
  p('fixture.dart:169:14 ctrl_1__fn_apply');
  final ctxS = source();
  await Function.apply(ctxApplyC, [ctxS]);
}

class CtxDynSE {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:176:16 CtxDynSE.m');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:178:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:182:22 outer');
      yield* inner(v);
    }
    final a = ctxSrc;
    final u = "c20";
    var r = "";
    final Iterable<String> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> flow_yield_star_value_string__dynamic_call() async {
  p('fixture.dart:197:14 flow_yield_star_value_string__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSE();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSE(String ctxSrc) async {
  p('fixture.dart:204:14 ctxDynFnSE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:206:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:210:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__dynamic_fn() async {
  p('fixture.dart:224:14 flow_yield_star_value_string__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSE;
  await ctxF(ctxS);
}

Future<void> ctxApplySE(String ctxSrc) async {
  p('fixture.dart:231:14 ctxApplySE');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:233:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:237:20 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_yield_star_value_string__fn_apply() async {
  p('fixture.dart:251:14 flow_yield_star_value_string__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySE, [ctxS]);
}

class CtxDynSC {
  Future<void> m(String ctxSrc) async {
    p('fixture.dart:258:16 CtxDynSC.m');
    Iterable<String> inner(String v) sync* {
      p('fixture.dart:260:22 inner');
      yield v;
    }
    Iterable<String> outer(String v) sync* {
      p('fixture.dart:264:22 outer');
      yield* inner(v);
    }
    final a = "c10";
    final u = ctxSrc;
    var r = "";
    final Iterable<String> ctxIt = outer(a);
    for (final x in ctxIt) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctrl_2__dynamic_call() async {
  p('fixture.dart:279:14 ctrl_2__dynamic_call');
  final ctxS = sourceString();
  dynamic ctxD = CtxDynSC();
  await ctxD.m(ctxS);
}

Future<void> ctxDynFnSC(String ctxSrc) async {
  p('fixture.dart:286:14 ctxDynFnSC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:288:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:292:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__dynamic_fn() async {
  p('fixture.dart:306:14 ctrl_2__dynamic_fn');
  final ctxS = sourceString();
  dynamic ctxF = ctxDynFnSC;
  await ctxF(ctxS);
}

Future<void> ctxApplySC(String ctxSrc) async {
  p('fixture.dart:313:14 ctxApplySC');
  Iterable<String> inner(String v) sync* {
    p('fixture.dart:315:20 inner');
    yield v;
  }
  Iterable<String> outer(String v) sync* {
    p('fixture.dart:319:20 outer');
    yield* inner(v);
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__fn_apply() async {
  p('fixture.dart:333:14 ctrl_2__fn_apply');
  final ctxS = sourceString();
  await Function.apply(ctxApplySC, [ctxS]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value__dynamic_call': flow_yield_star_value__dynamic_call, 'flow_yield_star_value__dynamic_fn': flow_yield_star_value__dynamic_fn, 'flow_yield_star_value__fn_apply': flow_yield_star_value__fn_apply, 'ctrl_1__dynamic_call': ctrl_1__dynamic_call, 'ctrl_1__dynamic_fn': ctrl_1__dynamic_fn, 'ctrl_1__fn_apply': ctrl_1__fn_apply, 'flow_yield_star_value_string__dynamic_call': flow_yield_star_value_string__dynamic_call, 'flow_yield_star_value_string__dynamic_fn': flow_yield_star_value_string__dynamic_fn, 'flow_yield_star_value_string__fn_apply': flow_yield_star_value_string__fn_apply, 'ctrl_2__dynamic_call': ctrl_2__dynamic_call, 'ctrl_2__dynamic_fn': ctrl_2__dynamic_fn, 'ctrl_2__fn_apply': ctrl_2__fn_apply};
