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
  var x = ctxSrc, y = 20;
  return x;
}

void flow_declarator_initializer__call() {
  p('fixture.dart:19:6 flow_declarator_initializer__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_declarator_initializer__generic() {
  p('fixture.dart:26:6 flow_declarator_initializer__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:33:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = ctxSrc, y = 20;
  return x;
}

void flow_declarator_initializer__file() {
  p('fixture.dart:40:6 flow_declarator_initializer__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_declarator_initializer__pkg() {
  p('fixture.dart:47:6 flow_declarator_initializer__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_declarator_initializer__closure() {
  p('fixture.dart:54:6 flow_declarator_initializer__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    var x = ctxSrc, y = 20;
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
    p('fixture.dart:71:7 CtxImplE.run');
    var x = ctxSrc, y = 20;
    return x;
  }
}

void flow_declarator_initializer__iface() {
  p('fixture.dart:78:6 flow_declarator_initializer__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:89:8 CtxBoxE.run');
    var x = ctxSrc, y = 20;
    this.f = x;
  }
}

void flow_declarator_initializer__field() {
  p('fixture.dart:96:6 flow_declarator_initializer__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:105:11 ctxElemE');
  var x = ctxSrc, y = 20;
  return <int>[x];
}

void flow_declarator_initializer__elem() {
  p('fixture.dart:111:6 flow_declarator_initializer__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:119:5 ctxCallC');
  var x = 10, y = ctxSrc;
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:125:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:132:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:139:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10, y = ctxSrc;
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:146:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:153:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:160:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:163:17 func-lit');
    var x = 10, y = ctxSrc;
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
    p('fixture.dart:177:7 CtxImplC.run');
    var x = 10, y = ctxSrc;
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:184:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:195:8 CtxBoxC.run');
    var x = 10, y = ctxSrc;
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:202:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:211:11 ctxElemC');
  var x = 10, y = ctxSrc;
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:217:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:226:7 CtxMixinE.run');
    var x = ctxSrc, y = 20;
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_declarator_initializer__mixin() {
  p('fixture.dart:235:6 flow_declarator_initializer__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:244:7 CtxMixinC.run');
    var x = 10, y = ctxSrc;
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:253:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declarator_initializer__call': flow_declarator_initializer__call, 'flow_declarator_initializer__generic': flow_declarator_initializer__generic, 'flow_declarator_initializer__file': flow_declarator_initializer__file, 'flow_declarator_initializer__pkg': flow_declarator_initializer__pkg, 'flow_declarator_initializer__closure': flow_declarator_initializer__closure, 'flow_declarator_initializer__iface': flow_declarator_initializer__iface, 'flow_declarator_initializer__field': flow_declarator_initializer__field, 'flow_declarator_initializer__elem': flow_declarator_initializer__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_declarator_initializer__mixin': flow_declarator_initializer__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
