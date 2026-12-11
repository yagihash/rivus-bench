import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> giveflow_async_star_yield__call(int v) async* {
  p('fixture.dart:13:13 giveflow_async_star_yield__call');
  yield v;
}

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:18:13 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__call(a)) {
    r = x;
  }
  return r;
}

Future<void> flow_async_star_yield__call() async {
  p('fixture.dart:29:14 flow_async_star_yield__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__generic(int v) async* {
  p('fixture.dart:36:13 giveflow_async_star_yield__generic');
  yield v;
}

Future<void> flow_async_star_yield__generic() async {
  p('fixture.dart:41:14 flow_async_star_yield__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:48:13 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__generic(a)) {
    r = x;
  }
  return r;
}

Stream<int> giveflow_async_star_yield__file(int v) async* {
  p('fixture.dart:60:13 giveflow_async_star_yield__file');
  yield v;
}

Future<void> flow_async_star_yield__file() async {
  p('fixture.dart:65:14 flow_async_star_yield__file');
  final ctxS = source();
  final ctxR = await ctxFileE(ctxS);
  sink(ctxR);
}

Future<void> flow_async_star_yield__pkg() async {
  p('fixture.dart:72:14 flow_async_star_yield__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__closure(int v) async* {
  p('fixture.dart:79:13 giveflow_async_star_yield__closure');
  yield v;
}

Future<void> flow_async_star_yield__closure() async {
  p('fixture.dart:84:14 flow_async_star_yield__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:87:17 func-lit');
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
  p('fixture.dart:101:13 giveflow_async_star_yield__iface');
  yield v;
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:111:15 CtxImplE.run');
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
  p('fixture.dart:123:14 flow_async_star_yield__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> giveflow_async_star_yield__field(int v) async* {
  p('fixture.dart:131:13 giveflow_async_star_yield__field');
  yield v;
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:139:16 CtxBoxE.run');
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
  p('fixture.dart:151:14 flow_async_star_yield__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__elem(int v) async* {
  p('fixture.dart:160:13 giveflow_async_star_yield__elem');
  yield v;
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:165:19 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__elem(a)) {
    r = x;
  }
  return <int>[r];
}

Future<void> flow_async_star_yield__elem() async {
  p('fixture.dart:176:14 flow_async_star_yield__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> givectrl_1__call(int v) async* {
  p('fixture.dart:184:13 givectrl_1__call');
  yield v;
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:189:13 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__call(a)) {
    r = x;
  }
  return r;
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:200:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Stream<int> givectrl_1__generic(int v) async* {
  p('fixture.dart:207:13 givectrl_1__generic');
  yield v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:212:14 ctrl_1__generic');
  final ctxS = source();
  final ctxR = await ctxGenC(ctxS);
  sink(ctxR);
}

Future<int> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:219:13 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__generic(a)) {
    r = x;
  }
  return r;
}

Stream<int> givectrl_1__file(int v) async* {
  p('fixture.dart:231:13 givectrl_1__file');
  yield v;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:236:14 ctrl_1__file');
  final ctxS = source();
  final ctxR = await ctxFileC(ctxS);
  sink(ctxR);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:243:14 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

Stream<int> givectrl_1__closure(int v) async* {
  p('fixture.dart:250:13 givectrl_1__closure');
  yield v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:255:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:258:17 func-lit');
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
  p('fixture.dart:272:13 givectrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:282:15 CtxImplC.run');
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
  p('fixture.dart:294:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> givectrl_1__field(int v) async* {
  p('fixture.dart:302:13 givectrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:310:16 CtxBoxC.run');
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
  p('fixture.dart:322:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> givectrl_1__elem(int v) async* {
  p('fixture.dart:331:13 givectrl_1__elem');
  yield v;
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:336:19 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__elem(a)) {
    r = x;
  }
  return <int>[r];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:347:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> giveflow_async_star_yield__mixin(int v) async* {
  p('fixture.dart:355:13 giveflow_async_star_yield__mixin');
  yield v;
}

mixin CtxMixinE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:361:15 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    var r = 0;
    await for (final x in giveflow_async_star_yield__mixin(a)) {
      r = x;
    }
    return r;
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_async_star_yield__mixin() async {
  p('fixture.dart:375:14 flow_async_star_yield__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

Stream<int> givectrl_1__mixin(int v) async* {
  p('fixture.dart:383:13 givectrl_1__mixin');
  yield v;
}

mixin CtxMixinC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:389:15 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    var r = 0;
    await for (final x in givectrl_1__mixin(a)) {
      r = x;
    }
    return r;
  }
}

class CtxHostC with CtxMixinC {}

Future<void> ctrl_1__mixin() async {
  p('fixture.dart:403:14 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_star_yield__call': flow_async_star_yield__call, 'flow_async_star_yield__generic': flow_async_star_yield__generic, 'flow_async_star_yield__file': flow_async_star_yield__file, 'flow_async_star_yield__pkg': flow_async_star_yield__pkg, 'flow_async_star_yield__closure': flow_async_star_yield__closure, 'flow_async_star_yield__iface': flow_async_star_yield__iface, 'flow_async_star_yield__field': flow_async_star_yield__field, 'flow_async_star_yield__elem': flow_async_star_yield__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_async_star_yield__mixin': flow_async_star_yield__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
