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
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

void flow_eq_right__call() {
  p('fixture.dart:23:6 flow_eq_right__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_eq_right__generic() {
  p('fixture.dart:30:6 flow_eq_right__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:37:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

void flow_eq_right__file() {
  p('fixture.dart:48:6 flow_eq_right__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_eq_right__pkg() {
  p('fixture.dart:55:6 flow_eq_right__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_eq_right__closure() {
  p('fixture.dart:62:6 flow_eq_right__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:65:17 func-lit');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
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
    p('fixture.dart:83:7 CtxImplE.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  }
}

void flow_eq_right__iface() {
  p('fixture.dart:94:6 flow_eq_right__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:105:8 CtxBoxE.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    this.f = x;
  }
}

void flow_eq_right__field() {
  p('fixture.dart:116:6 flow_eq_right__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:125:11 ctxElemE');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return <int>[x];
}

void flow_eq_right__elem() {
  p('fixture.dart:135:6 flow_eq_right__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:143:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:153:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:160:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:167:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:178:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:185:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:192:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:195:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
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
    p('fixture.dart:213:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:224:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:235:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:246:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:255:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:265:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:274:7 CtxMixinE.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_eq_right__mixin() {
  p('fixture.dart:287:6 flow_eq_right__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:296:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:309:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_eq_right__call': flow_eq_right__call, 'flow_eq_right__generic': flow_eq_right__generic, 'flow_eq_right__file': flow_eq_right__file, 'flow_eq_right__pkg': flow_eq_right__pkg, 'flow_eq_right__closure': flow_eq_right__closure, 'flow_eq_right__iface': flow_eq_right__iface, 'flow_eq_right__field': flow_eq_right__field, 'flow_eq_right__elem': flow_eq_right__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_eq_right__mixin': flow_eq_right__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
