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
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  return l.last;
}

void flow_for_3_body__call() {
  p('fixture.dart:22:6 flow_for_3_body__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_for_3_body__generic() {
  p('fixture.dart:29:6 flow_for_3_body__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  return l.last;
}

void flow_for_3_body__file() {
  p('fixture.dart:46:6 flow_for_3_body__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_for_3_body__pkg() {
  p('fixture.dart:53:6 flow_for_3_body__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_for_3_body__closure() {
  p('fixture.dart:60:6 flow_for_3_body__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:80:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    return l.last;
  }
}

void flow_for_3_body__iface() {
  p('fixture.dart:90:6 flow_for_3_body__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:101:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    this.f = l.last;
  }
}

void flow_for_3_body__field() {
  p('fixture.dart:111:6 flow_for_3_body__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:120:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  return <int>[l.last];
}

void flow_for_3_body__elem() {
  p('fixture.dart:129:6 flow_for_3_body__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:137:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  return l.last;
}

void ctrl_1__call() {
  p('fixture.dart:146:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:153:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:160:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  return l.last;
}

void ctrl_1__file() {
  p('fixture.dart:170:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:177:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:184:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:187:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:204:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    return l.last;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:214:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:225:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    this.f = l.last;
  }
}

void ctrl_1__field() {
  p('fixture.dart:235:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:244:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  return <int>[l.last];
}

void ctrl_1__elem() {
  p('fixture.dart:253:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:262:7 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    return l.last;
  }
}

class CtxHostE with CtxMixinE {}

void flow_for_3_body__mixin() {
  p('fixture.dart:274:6 flow_for_3_body__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:283:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    return l.last;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:295:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_3_body__call': flow_for_3_body__call, 'flow_for_3_body__generic': flow_for_3_body__generic, 'flow_for_3_body__file': flow_for_3_body__file, 'flow_for_3_body__pkg': flow_for_3_body__pkg, 'flow_for_3_body__closure': flow_for_3_body__closure, 'flow_for_3_body__iface': flow_for_3_body__iface, 'flow_for_3_body__field': flow_for_3_body__field, 'flow_for_3_body__elem': flow_for_3_body__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_for_3_body__mixin': flow_for_3_body__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
