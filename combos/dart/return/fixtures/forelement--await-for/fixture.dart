import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genvflow_await_for_elem__call(int v) async* {
  p('fixture.dart:13:13 genvflow_await_for_elem__call');
  yield v;
}

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:18:13 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__call(a)) x];
  return l[0];
}

Future<void> flow_await_for_elem__call() async {
  p('fixture.dart:26:14 flow_await_for_elem__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__generic(int v) async* {
  p('fixture.dart:33:13 genvflow_await_for_elem__generic');
  yield v;
}

Future<void> flow_await_for_elem__generic() async {
  p('fixture.dart:38:14 flow_await_for_elem__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:45:13 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__generic(a)) x];
  return l[0];
}

Stream<int> genvflow_await_for_elem__file(int v) async* {
  p('fixture.dart:54:13 genvflow_await_for_elem__file');
  yield v;
}

Future<void> flow_await_for_elem__file() async {
  p('fixture.dart:59:14 flow_await_for_elem__file');
  final ctxS = source();
  final ctxR = await ctxFileE(ctxS);
  sink(ctxR);
}

Future<void> flow_await_for_elem__pkg() async {
  p('fixture.dart:66:14 flow_await_for_elem__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__closure(int v) async* {
  p('fixture.dart:73:13 genvflow_await_for_elem__closure');
  yield v;
}

Future<void> flow_await_for_elem__closure() async {
  p('fixture.dart:78:14 flow_await_for_elem__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:81:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__closure(a)) x];
    return l[0];
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__iface(int v) async* {
  p('fixture.dart:92:13 genvflow_await_for_elem__iface');
  yield v;
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:102:15 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__iface(a)) x];
    return l[0];
  }
}

Future<void> flow_await_for_elem__iface() async {
  p('fixture.dart:111:14 flow_await_for_elem__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genvflow_await_for_elem__field(int v) async* {
  p('fixture.dart:119:13 genvflow_await_for_elem__field');
  yield v;
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:127:16 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__field(a)) x];
    this.f = l[0];
  }
}

Future<void> flow_await_for_elem__field() async {
  p('fixture.dart:136:14 flow_await_for_elem__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__elem(int v) async* {
  p('fixture.dart:145:13 genvflow_await_for_elem__elem');
  yield v;
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:150:19 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__elem(a)) x];
  return <int>[l[0]];
}

Future<void> flow_await_for_elem__elem() async {
  p('fixture.dart:158:14 flow_await_for_elem__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> genvctrl_1__call(int v) async* {
  p('fixture.dart:166:13 genvctrl_1__call');
  yield v;
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:171:13 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__call(a)) x];
  return l[0];
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:179:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Stream<int> genvctrl_1__generic(int v) async* {
  p('fixture.dart:186:13 genvctrl_1__generic');
  yield v;
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:191:14 ctrl_1__generic');
  final ctxS = source();
  final ctxR = await ctxGenC(ctxS);
  sink(ctxR);
}

Future<int> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:198:13 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__generic(a)) x];
  return l[0];
}

Stream<int> genvctrl_1__file(int v) async* {
  p('fixture.dart:207:13 genvctrl_1__file');
  yield v;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:212:14 ctrl_1__file');
  final ctxS = source();
  final ctxR = await ctxFileC(ctxS);
  sink(ctxR);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:219:14 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

Stream<int> genvctrl_1__closure(int v) async* {
  p('fixture.dart:226:13 genvctrl_1__closure');
  yield v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:231:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:234:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__closure(a)) x];
    return l[0];
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Stream<int> genvctrl_1__iface(int v) async* {
  p('fixture.dart:245:13 genvctrl_1__iface');
  yield v;
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:255:15 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__iface(a)) x];
    return l[0];
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:264:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Stream<int> genvctrl_1__field(int v) async* {
  p('fixture.dart:272:13 genvctrl_1__field');
  yield v;
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:280:16 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__field(a)) x];
    this.f = l[0];
  }
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:289:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Stream<int> genvctrl_1__elem(int v) async* {
  p('fixture.dart:298:13 genvctrl_1__elem');
  yield v;
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:303:19 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__elem(a)) x];
  return <int>[l[0]];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:311:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Stream<int> genvflow_await_for_elem__mixin(int v) async* {
  p('fixture.dart:319:13 genvflow_await_for_elem__mixin');
  yield v;
}

mixin CtxMixinE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:325:15 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final l = [await for (final x in genvflow_await_for_elem__mixin(a)) x];
    return l[0];
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_await_for_elem__mixin() async {
  p('fixture.dart:336:14 flow_await_for_elem__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

Stream<int> genvctrl_1__mixin(int v) async* {
  p('fixture.dart:344:13 genvctrl_1__mixin');
  yield v;
}

mixin CtxMixinC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:350:15 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final l = [await for (final x in genvctrl_1__mixin(a)) x];
    return l[0];
  }
}

class CtxHostC with CtxMixinC {}

Future<void> ctrl_1__mixin() async {
  p('fixture.dart:361:14 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem__call': flow_await_for_elem__call, 'flow_await_for_elem__generic': flow_await_for_elem__generic, 'flow_await_for_elem__file': flow_await_for_elem__file, 'flow_await_for_elem__pkg': flow_await_for_elem__pkg, 'flow_await_for_elem__closure': flow_await_for_elem__closure, 'flow_await_for_elem__iface': flow_await_for_elem__iface, 'flow_await_for_elem__field': flow_await_for_elem__field, 'flow_await_for_elem__elem': flow_await_for_elem__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_await_for_elem__mixin': flow_await_for_elem__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
