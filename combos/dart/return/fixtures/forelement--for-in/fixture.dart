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
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void flow_for_in_elem__call() {
  p('fixture.dart:23:6 flow_for_in_elem__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_for_in_elem__generic() {
  p('fixture.dart:30:6 flow_for_in_elem__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:37:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void flow_for_in_elem__file() {
  p('fixture.dart:48:6 flow_for_in_elem__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_for_in_elem__pkg() {
  p('fixture.dart:55:6 flow_for_in_elem__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_for_in_elem__closure() {
  p('fixture.dart:62:6 flow_for_in_elem__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:65:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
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
    p('fixture.dart:83:7 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

void flow_for_in_elem__iface() {
  p('fixture.dart:94:6 flow_for_in_elem__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:105:8 CtxBoxE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    this.f = l.last;
  }
}

void flow_for_in_elem__field() {
  p('fixture.dart:116:6 flow_for_in_elem__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:125:11 ctxElemE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return <int>[l.last];
}

void flow_for_in_elem__elem() {
  p('fixture.dart:135:6 flow_for_in_elem__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:143:5 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void flow_for_in_cond__call() {
  p('fixture.dart:153:6 flow_for_in_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_for_in_cond__generic() {
  p('fixture.dart:160:6 flow_for_in_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:167:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void flow_for_in_cond__file() {
  p('fixture.dart:178:6 flow_for_in_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_for_in_cond__pkg() {
  p('fixture.dart:185:6 flow_for_in_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_for_in_cond__closure() {
  p('fixture.dart:192:6 flow_for_in_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:195:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:213:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

void flow_for_in_cond__iface() {
  p('fixture.dart:224:6 flow_for_in_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:235:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    this.f = l.last;
  }
}

void flow_for_in_cond__field() {
  p('fixture.dart:246:6 flow_for_in_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:255:11 ctxElemI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return <int>[l.last];
}

void flow_for_in_cond__elem() {
  p('fixture.dart:265:6 flow_for_in_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:273:5 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void ctrl_1__call() {
  p('fixture.dart:283:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:290:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:297:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return l.last;
}

void ctrl_1__file() {
  p('fixture.dart:308:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:315:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:322:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:325:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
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
    p('fixture.dart:343:7 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:354:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:365:8 CtxBoxC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    this.f = l.last;
  }
}

void ctrl_1__field() {
  p('fixture.dart:376:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:385:11 ctxElemC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  return <int>[l.last];
}

void ctrl_1__elem() {
  p('fixture.dart:395:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:404:7 CtxMixinE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

class CtxHostE with CtxMixinE {}

void flow_for_in_elem__mixin() {
  p('fixture.dart:417:6 flow_for_in_elem__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:426:7 CtxMixinI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

class CtxHostI with CtxMixinI {}

void flow_for_in_cond__mixin() {
  p('fixture.dart:439:6 flow_for_in_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:448:7 CtxMixinC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final src = c >= 0 && d() ? [a] : <int>[];
    final l = [0, for (final x in src) x];
    return l.last;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:461:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_in_elem__call': flow_for_in_elem__call, 'flow_for_in_elem__generic': flow_for_in_elem__generic, 'flow_for_in_elem__file': flow_for_in_elem__file, 'flow_for_in_elem__pkg': flow_for_in_elem__pkg, 'flow_for_in_elem__closure': flow_for_in_elem__closure, 'flow_for_in_elem__iface': flow_for_in_elem__iface, 'flow_for_in_elem__field': flow_for_in_elem__field, 'flow_for_in_elem__elem': flow_for_in_elem__elem, 'flow_for_in_cond__call': flow_for_in_cond__call, 'flow_for_in_cond__generic': flow_for_in_cond__generic, 'flow_for_in_cond__file': flow_for_in_cond__file, 'flow_for_in_cond__pkg': flow_for_in_cond__pkg, 'flow_for_in_cond__closure': flow_for_in_cond__closure, 'flow_for_in_cond__iface': flow_for_in_cond__iface, 'flow_for_in_cond__field': flow_for_in_cond__field, 'flow_for_in_cond__elem': flow_for_in_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_for_in_elem__mixin': flow_for_in_elem__mixin, 'flow_for_in_cond__mixin': flow_for_in_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
