import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> giveflow_async_star_yield__call(int v) async* {
  p('fixture.dart:10:13 giveflow_async_star_yield__call');
  yield v;
}

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:15:13 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__call(a)) {
    r = x;
  }
  return r;
}

Future<void> flow_async_star_yield__call() async {
  p('fixture.dart:26:14 flow_async_star_yield__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__generic(int v) async* {
  p('fixture.dart:33:13 giveflow_async_star_yield__generic');
  yield v;
}

Future<void> flow_async_star_yield__generic() async {
  p('fixture.dart:38:14 flow_async_star_yield__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:45:13 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__generic(a)) {
    r = x;
  }
  return r;
}

Stream<int> giveflow_async_star_yield__closure(int v) async* {
  p('fixture.dart:57:13 giveflow_async_star_yield__closure');
  yield v;
}

Future<void> flow_async_star_yield__closure() async {
  p('fixture.dart:62:14 flow_async_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:65:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__closure(a)) {
      r = x;
    }
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__iface(int v) async* {
  p('fixture.dart:79:13 giveflow_async_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:89:15 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__iface(a)) {
      r = x;
    }
    return r;
  }
}

Future<void> flow_async_star_yield__iface() async {
  p('fixture.dart:101:14 flow_async_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> giveflow_async_star_yield__field(int v) async* {
  p('fixture.dart:109:13 giveflow_async_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:117:16 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__field(a)) {
      r = x;
    }
    this.f = r;
  }
}

Future<void> flow_async_star_yield__field() async {
  p('fixture.dart:129:14 flow_async_star_yield__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__elem(int v) async* {
  p('fixture.dart:138:13 giveflow_async_star_yield__elem');
  yield v;
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:143:19 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__elem(a)) {
    r = x;
  }
  return <int>[r];
}

Future<void> flow_async_star_yield__elem() async {
  p('fixture.dart:154:14 flow_async_star_yield__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> givectrl_1__call(int v) async* {
  p('fixture.dart:162:13 givectrl_1__call');
  yield v;
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:167:13 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__call(a)) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:178:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Stream<int> givectrl_1__generic(int v) async* {
  p('fixture.dart:185:13 givectrl_1__generic');
  yield v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:190:14 ctrl_1__generic');
  final ctxS = source();
  final ctxR = await ctxGenC(ctxS);
  sink(ctxR);
}

Future<int> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:197:13 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__generic(a)) {
    r = x;
  }
  return r;
}

Stream<int> givectrl_1__closure(int v) async* {
  p('fixture.dart:209:13 givectrl_1__closure');
  yield v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:214:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:217:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__closure(a)) {
      r = x;
    }
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> givectrl_1__iface(int v) async* {
  p('fixture.dart:231:13 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:241:15 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__iface(a)) {
      r = x;
    }
    return r;
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:253:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> givectrl_1__field(int v) async* {
  p('fixture.dart:261:13 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:269:16 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__field(a)) {
      r = x;
    }
    this.f = r;
  }
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:281:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> givectrl_1__elem(int v) async* {
  p('fixture.dart:290:13 givectrl_1__elem');
  yield v;
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:295:19 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__elem(a)) {
    r = x;
  }
  return <int>[r];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:306:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield__call': flow_async_star_yield__call, 'flow_async_star_yield__generic': flow_async_star_yield__generic, 'flow_async_star_yield__closure': flow_async_star_yield__closure, 'flow_async_star_yield__iface': flow_async_star_yield__iface, 'flow_async_star_yield__field': flow_async_star_yield__field, 'flow_async_star_yield__elem': flow_async_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
