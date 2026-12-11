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
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  return b;
}

void flow_recpat_named__call() {
  p('fixture.dart:21:6 flow_recpat_named__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_recpat_named__generic() {
  p('fixture.dart:28:6 flow_recpat_named__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:5 ctxGenE');
  final int ctxSrc = ctxP;
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  return b;
}

void flow_recpat_named__file() {
  p('fixture.dart:44:6 flow_recpat_named__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_recpat_named__pkg() {
  p('fixture.dart:51:6 flow_recpat_named__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_recpat_named__closure() {
  p('fixture.dart:58:6 flow_recpat_named__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    return b;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:77:7 CtxImplE.run');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    return b;
  }
}

void flow_recpat_named__iface() {
  p('fixture.dart:86:6 flow_recpat_named__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxBoxE.run');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    this.f = b;
  }
}

void flow_recpat_named__field() {
  p('fixture.dart:106:6 flow_recpat_named__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:115:11 ctxElemE');
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  return <int>[b];
}

void flow_recpat_named__elem() {
  p('fixture.dart:123:6 flow_recpat_named__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:131:5 ctxCallC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  return b;
}

void ctrl_1__call() {
  p('fixture.dart:139:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:146:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:153:5 ctxGenC');
  final int ctxSrc = ctxP;
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  return b;
}

void ctrl_1__file() {
  p('fixture.dart:162:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:169:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:176:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:179:17 func-lit');
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    return b;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:195:7 CtxImplC.run');
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    return b;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:204:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:215:8 CtxBoxC.run');
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    this.f = b;
  }
}

void ctrl_1__field() {
  p('fixture.dart:224:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:233:11 ctxElemC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  return <int>[b];
}

void ctrl_1__elem() {
  p('fixture.dart:241:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:250:7 CtxMixinE.run');
    final r = (10, x: ctxSrc);
    final u = 30;
    var (_, x: b) = r;
    return b;
  }
}

class CtxHostE with CtxMixinE {}

void flow_recpat_named__mixin() {
  p('fixture.dart:261:6 flow_recpat_named__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:270:7 CtxMixinC.run');
    final r = (10, x: 20);
    final u = ctxSrc;
    var (_, x: b) = r;
    return b;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:281:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_recpat_named__call': flow_recpat_named__call, 'flow_recpat_named__generic': flow_recpat_named__generic, 'flow_recpat_named__file': flow_recpat_named__file, 'flow_recpat_named__pkg': flow_recpat_named__pkg, 'flow_recpat_named__closure': flow_recpat_named__closure, 'flow_recpat_named__iface': flow_recpat_named__iface, 'flow_recpat_named__field': flow_recpat_named__field, 'flow_recpat_named__elem': flow_recpat_named__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_recpat_named__mixin': flow_recpat_named__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
