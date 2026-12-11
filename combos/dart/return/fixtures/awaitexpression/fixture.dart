import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxCallE(int ctxSrc) async {
  p('fixture.dart:13:13 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  return r;
}

Future<void> flow_await_future_value__call() async {
  p('fixture.dart:21:14 flow_await_future_value__call');
  final ctxS = source();
  final ctxR = await ctxCallE(ctxS);
  sink(ctxR);
}

Future<void> flow_await_future_value__generic() async {
  p('fixture.dart:28:14 flow_await_future_value__generic');
  final ctxS = source();
  final ctxR = await ctxGenE(ctxS);
  sink(ctxR);
}

Future<int> ctxGenE<T extends int>(T ctxP) async {
  p('fixture.dart:35:13 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  return r;
}

Future<void> flow_await_future_value__file() async {
  p('fixture.dart:44:14 flow_await_future_value__file');
  final ctxS = source();
  final ctxR = await ctxFileE(ctxS);
  sink(ctxR);
}

Future<void> flow_await_future_value__pkg() async {
  p('fixture.dart:51:14 flow_await_future_value__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

Future<void> flow_await_future_value__closure() async {
  p('fixture.dart:58:14 flow_await_future_value__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:61:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  Future<int> run(int src);
}

class CtxImplE implements CtxRunnerE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:77:15 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    return r;
  }
}

Future<void> flow_await_future_value__iface() async {
  p('fixture.dart:86:14 flow_await_future_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:97:16 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    this.f = r;
  }
}

Future<void> flow_await_future_value__field() async {
  p('fixture.dart:106:14 flow_await_future_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Future<List<int>> ctxElemE(int ctxSrc) async {
  p('fixture.dart:115:19 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  return <int>[r];
}

Future<void> flow_await_future_value__elem() async {
  p('fixture.dart:123:14 flow_await_future_value__elem');
  final ctxS = source();
  final ctxE = await ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

Future<int> ctxCallC(int ctxSrc) async {
  p('fixture.dart:131:13 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  return r;
}

Future<void> ctrl_1__call() async {
  p('fixture.dart:139:14 ctrl_1__call');
  final ctxS = source();
  final ctxR = await ctxCallC(ctxS);
  sink(ctxR);
}

Future<void> ctrl_1__generic() async {
  p('fixture.dart:146:14 ctrl_1__generic');
  final ctxS = source();
  final ctxR = await ctxGenC(ctxS);
  sink(ctxR);
}

Future<int> ctxGenC<T extends int>(T ctxP) async {
  p('fixture.dart:153:13 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  return r;
}

Future<void> ctrl_1__file() async {
  p('fixture.dart:162:14 ctrl_1__file');
  final ctxS = source();
  final ctxR = await ctxFileC(ctxS);
  sink(ctxR);
}

Future<void> ctrl_1__pkg() async {
  p('fixture.dart:169:14 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = await carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

Future<void> ctrl_1__closure() async {
  p('fixture.dart:176:14 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () async {
    p('fixture.dart:179:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    return r;
  };
  final ctxR = await ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  Future<int> run(int src);
}

class CtxImplC implements CtxRunnerC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:195:15 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    return r;
  }
}

Future<void> ctrl_1__iface() async {
  p('fixture.dart:204:14 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = await ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  Future<void> run(int ctxSrc) async {
    p('fixture.dart:215:16 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    this.f = r;
  }
}

Future<void> ctrl_1__field() async {
  p('fixture.dart:224:14 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  await ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

Future<List<int>> ctxElemC(int ctxSrc) async {
  p('fixture.dart:233:19 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  return <int>[r];
}

Future<void> ctrl_1__elem() async {
  p('fixture.dart:241:14 ctrl_1__elem');
  final ctxS = source();
  final ctxE = await ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:250:15 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = await Future<int>.value(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

Future<void> flow_await_future_value__mixin() async {
  p('fixture.dart:261:14 flow_await_future_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  Future<int> run(int ctxSrc) async {
    p('fixture.dart:270:15 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = await Future<int>.value(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

Future<void> ctrl_1__mixin() async {
  p('fixture.dart:281:14 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = await ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_future_value__call': flow_await_future_value__call, 'flow_await_future_value__generic': flow_await_future_value__generic, 'flow_await_future_value__file': flow_await_future_value__file, 'flow_await_future_value__pkg': flow_await_future_value__pkg, 'flow_await_future_value__closure': flow_await_future_value__closure, 'flow_await_future_value__iface': flow_await_future_value__iface, 'flow_await_future_value__field': flow_await_future_value__field, 'flow_await_future_value__elem': flow_await_future_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_await_future_value__mixin': flow_await_future_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
