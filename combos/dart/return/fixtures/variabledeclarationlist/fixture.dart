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
  var x = ctxSrc, y = x + 20;
  return y;
}

void flow_list_earlier_declarator__call() {
  p('fixture.dart:20:6 flow_list_earlier_declarator__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_list_earlier_declarator__generic() {
  p('fixture.dart:27:6 flow_list_earlier_declarator__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

void flow_list_earlier_declarator__file() {
  p('fixture.dart:42:6 flow_list_earlier_declarator__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_list_earlier_declarator__pkg() {
  p('fixture.dart:49:6 flow_list_earlier_declarator__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_list_earlier_declarator__closure() {
  p('fixture.dart:56:6 flow_list_earlier_declarator__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    return y;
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
    var x = ctxSrc, y = x + 20;
    return y;
  }
}

void flow_list_earlier_declarator__iface() {
  p('fixture.dart:82:6 flow_list_earlier_declarator__iface');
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
    var x = ctxSrc, y = x + 20;
    this.f = y;
  }
}

void flow_list_earlier_declarator__field() {
  p('fixture.dart:101:6 flow_list_earlier_declarator__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:110:11 ctxElemE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return <int>[y];
}

void flow_list_earlier_declarator__elem() {
  p('fixture.dart:117:6 flow_list_earlier_declarator__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:125:5 ctxCallC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  return y;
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
  var x = 10, y = x + 20;
  return y;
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
    var x = 10, y = x + 20;
    return y;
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
    var x = 10, y = x + 20;
    return y;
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
    var x = 10, y = x + 20;
    this.f = y;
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
  var x = 10, y = x + 20;
  return <int>[y];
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
    var x = ctxSrc, y = x + 20;
    return y;
  }
}

class CtxHostE with CtxMixinE {}

void flow_list_earlier_declarator__mixin() {
  p('fixture.dart:248:6 flow_list_earlier_declarator__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:257:7 CtxMixinC.run');
    final u = ctxSrc;
    var x = 10, y = x + 20;
    return y;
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

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator__call': flow_list_earlier_declarator__call, 'flow_list_earlier_declarator__generic': flow_list_earlier_declarator__generic, 'flow_list_earlier_declarator__file': flow_list_earlier_declarator__file, 'flow_list_earlier_declarator__pkg': flow_list_earlier_declarator__pkg, 'flow_list_earlier_declarator__closure': flow_list_earlier_declarator__closure, 'flow_list_earlier_declarator__iface': flow_list_earlier_declarator__iface, 'flow_list_earlier_declarator__field': flow_list_earlier_declarator__field, 'flow_list_earlier_declarator__elem': flow_list_earlier_declarator__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_list_earlier_declarator__mixin': flow_list_earlier_declarator__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
