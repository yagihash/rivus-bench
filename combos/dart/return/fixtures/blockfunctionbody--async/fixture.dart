import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> giveflow_async_return__call(int v) async {
  p('fixture.dart:13:13 giveflow_async_return__call');
  return v;
}

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:18:13 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__call(a);
  return r;
}

Future<void> flow_async_return__call() async {
  p('fixture.dart:26:14 flow_async_return__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Future<int> giveflow_async_return__generic(int v) async {
  p('fixture.dart:33:13 giveflow_async_return__generic');
  return v;
}

Future<void> flow_async_return__generic() async {
  p('fixture.dart:38:14 flow_async_return__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:45:13 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__generic(a);
  return r;
}

Future<int> giveflow_async_return__file(int v) async {
  p('fixture.dart:54:13 giveflow_async_return__file');
  return v;
}

Future<void> flow_async_return__file() async {
  p('fixture.dart:59:14 flow_async_return__file');
  final ctxS = source();
  final ctxR = await ctxFileE(ctxS);
  sink(ctxR);
}

Future<void> flow_async_return__pkg() async {
  p('fixture.dart:66:14 flow_async_return__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

Future<int> giveflow_async_return__closure(int v) async {
  p('fixture.dart:73:13 giveflow_async_return__closure');
  return v;
}

Future<void> flow_async_return__closure() async {
  p('fixture.dart:78:14 flow_async_return__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:81:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__closure(a);
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Future<int> giveflow_async_return__iface(int v) async {
  p('fixture.dart:92:13 giveflow_async_return__iface');
  return v;
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:102:15 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__iface(a);
    return r;
  }
}

Future<void> flow_async_return__iface() async {
  p('fixture.dart:111:14 flow_async_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Future<int> giveflow_async_return__field(int v) async {
  p('fixture.dart:119:13 giveflow_async_return__field');
  return v;
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:127:16 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__field(a);
    this.f = r;
  }
}

Future<void> flow_async_return__field() async {
  p('fixture.dart:136:14 flow_async_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Future<int> giveflow_async_return__elem(int v) async {
  p('fixture.dart:145:13 giveflow_async_return__elem');
  return v;
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:150:19 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__elem(a);
  return <int>[r];
}

Future<void> flow_async_return__elem() async {
  p('fixture.dart:158:14 flow_async_return__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Future<int> givectrl_1__call(int v) async {
  p('fixture.dart:166:13 givectrl_1__call');
  return v;
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:171:13 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__call(a);
  return r;
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:179:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Future<int> givectrl_1__generic(int v) async {
  p('fixture.dart:186:13 givectrl_1__generic');
  return v;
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
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__generic(a);
  return r;
}

Future<int> givectrl_1__file(int v) async {
  p('fixture.dart:207:13 givectrl_1__file');
  return v;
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

Future<int> givectrl_1__closure(int v) async {
  p('fixture.dart:226:13 givectrl_1__closure');
  return v;
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:231:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:234:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__closure(a);
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

Future<int> givectrl_1__iface(int v) async {
  p('fixture.dart:245:13 givectrl_1__iface');
  return v;
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:255:15 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__iface(a);
    return r;
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:264:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

Future<int> givectrl_1__field(int v) async {
  p('fixture.dart:272:13 givectrl_1__field');
  return v;
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:280:16 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__field(a);
    this.f = r;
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

Future<int> givectrl_1__elem(int v) async {
  p('fixture.dart:298:13 givectrl_1__elem');
  return v;
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:303:19 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__elem(a);
  return <int>[r];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:311:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Future<int> giveflow_async_return__mixin(int v) async {
  p('fixture.dart:319:13 giveflow_async_return__mixin');
  return v;
}

mixin CtxMixinE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:325:15 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__mixin(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_async_return__mixin() async {
  p('fixture.dart:336:14 flow_async_return__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

Future<int> givectrl_1__mixin(int v) async {
  p('fixture.dart:344:13 givectrl_1__mixin');
  return v;
}

mixin CtxMixinC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:350:15 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__mixin(a);
    return r;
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

final Map<String, dynamic Function()> flowVariants = {'flow_async_return__call': flow_async_return__call, 'flow_async_return__generic': flow_async_return__generic, 'flow_async_return__file': flow_async_return__file, 'flow_async_return__pkg': flow_async_return__pkg, 'flow_async_return__closure': flow_async_return__closure, 'flow_async_return__iface': flow_async_return__iface, 'flow_async_return__field': flow_async_return__field, 'flow_async_return__elem': flow_async_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_async_return__mixin': flow_async_return__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
