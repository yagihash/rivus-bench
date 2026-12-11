import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallE');
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  sink(x);
}

void flow_left__call() {
  p('fixture.dart:20:6 flow_left__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_left__generic() {
  p('fixture.dart:26:6 flow_left__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:32:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  sink(x);
}

void flow_left__file() {
  p('fixture.dart:40:6 flow_left__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_left__pkg() {
  p('fixture.dart:46:6 flow_left__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_left__closure() {
  p('fixture.dart:52:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:55:17 func-lit');
    final u = 30;
    final x = ctxSrc >>> (20 & 7);
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:69:8 CtxImplE.run');
    final u = 30;
    final x = ctxSrc >>> (20 & 7);
    sink(x);
  }
}

void flow_left__iface() {
  p('fixture.dart:77:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_left__field() {
  p('fixture.dart:88:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  sink(x);
}

void flow_left__elem() {
  p('fixture.dart:99:6 flow_left__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:109:6 ctxCallC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:116:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:122:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:128:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:136:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:142:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:148:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:151:17 func-lit');
    final u = ctxSrc;
    final x = 10 >>> (20 & 7);
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:165:8 CtxImplC.run');
    final u = ctxSrc;
    final x = 10 >>> (20 & 7);
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:173:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:184:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:195:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  sink(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:206:8 CtxMixinE.run');
    final u = 30;
    final x = ctxSrc >>> (20 & 7);
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_left__mixin() {
  p('fixture.dart:216:6 flow_left__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:224:8 CtxMixinC.run');
    final u = ctxSrc;
    final x = 10 >>> (20 & 7);
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:234:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__file': flow_left__file, 'flow_left__pkg': flow_left__pkg, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_left__mixin': flow_left__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
