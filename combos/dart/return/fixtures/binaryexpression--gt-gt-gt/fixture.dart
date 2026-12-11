import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallE');
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  return x;
}

void flow_left__call() {
  p('fixture.dart:20:6 flow_left__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_left__generic() {
  p('fixture.dart:27:6 flow_left__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  return x;
}

void flow_left__file() {
  p('fixture.dart:42:6 flow_left__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_left__pkg() {
  p('fixture.dart:49:6 flow_left__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_left__closure() {
  p('fixture.dart:56:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final u = 30;
    final x = ctxSrc >>> (20 & 7);
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:74:7 CtxImplE.run');
    final u = 30;
    final x = ctxSrc >>> (20 & 7);
    return x;
  }
}

void flow_left__iface() {
  p('fixture.dart:82:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:93:8 CtxBoxE.run');
    final u = 30;
    final x = ctxSrc >>> (20 & 7);
    this.f = x;
  }
}

void flow_left__field() {
  p('fixture.dart:101:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:110:11 ctxElemE');
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  return <int>[x];
}

void flow_left__elem() {
  p('fixture.dart:117:6 flow_left__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:125:5 ctxCallC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:132:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:139:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:146:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:154:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:161:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:168:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:171:17 func-lit');
    final u = ctxSrc;
    final x = 10 >>> (20 & 7);
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:186:7 CtxImplC.run');
    final u = ctxSrc;
    final x = 10 >>> (20 & 7);
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:194:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:205:8 CtxBoxC.run');
    final u = ctxSrc;
    final x = 10 >>> (20 & 7);
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:213:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:222:11 ctxElemC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:229:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:238:7 CtxMixinE.run');
    final u = 30;
    final x = ctxSrc >>> (20 & 7);
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_left__mixin() {
  p('fixture.dart:248:6 flow_left__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:257:7 CtxMixinC.run');
    final u = ctxSrc;
    final x = 10 >>> (20 & 7);
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:267:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__file': flow_left__file, 'flow_left__pkg': flow_left__pkg, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_left__mixin': flow_left__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
