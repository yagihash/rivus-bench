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
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  return x;
}

void flow_left__call() {
  p('fixture.dart:22:6 flow_left__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_left__generic() {
  p('fixture.dart:29:6 flow_left__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  return x;
}

void flow_left__file() {
  p('fixture.dart:46:6 flow_left__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_left__pkg() {
  p('fixture.dart:53:6 flow_left__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_left__closure() {
  p('fixture.dart:60:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:63:17 func-lit');
    final c = 30;
    final u = 40;
    final int? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? 20;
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
    p('fixture.dart:80:7 CtxImplE.run');
    final c = 30;
    final u = 40;
    final int? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? 20;
    return x;
  }
}

void flow_left__iface() {
  p('fixture.dart:90:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:101:8 CtxBoxE.run');
    final c = 30;
    final u = 40;
    final int? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? 20;
    this.f = x;
  }
}

void flow_left__field() {
  p('fixture.dart:111:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:120:11 ctxElemE');
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  return <int>[x];
}

void flow_left__elem() {
  p('fixture.dart:129:6 flow_left__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:137:5 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  return x;
}

void flow_cond__call() {
  p('fixture.dart:146:6 flow_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_cond__generic() {
  p('fixture.dart:153:6 flow_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:160:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  return x;
}

void flow_cond__file() {
  p('fixture.dart:170:6 flow_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_cond__pkg() {
  p('fixture.dart:177:6 flow_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_cond__closure() {
  p('fixture.dart:184:6 flow_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:187:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:204:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    return x;
  }
}

void flow_cond__iface() {
  p('fixture.dart:214:6 flow_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:225:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 40;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    this.f = x;
  }
}

void flow_cond__field() {
  p('fixture.dart:235:6 flow_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:244:11 ctxElemI');
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  return <int>[x];
}

void flow_cond__elem() {
  p('fixture.dart:253:6 flow_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:261:5 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:270:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:277:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:284:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:294:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:301:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:308:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:311:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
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
    p('fixture.dart:328:7 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:338:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:349:8 CtxBoxC.run');
    final c = 30;
    final u = ctxSrc;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:359:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:368:11 ctxElemC');
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:377:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:386:7 CtxMixinE.run');
    final c = 30;
    final u = 40;
    final int? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? 20;
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_left__mixin() {
  p('fixture.dart:398:6 flow_left__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:407:7 CtxMixinI.run');
    final c = ctxSrc;
    final u = 40;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_cond__mixin() {
  p('fixture.dart:419:6 flow_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:428:7 CtxMixinC.run');
    final c = 30;
    final u = ctxSrc;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:440:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__file': flow_left__file, 'flow_left__pkg': flow_left__pkg, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'flow_cond__call': flow_cond__call, 'flow_cond__generic': flow_cond__generic, 'flow_cond__file': flow_cond__file, 'flow_cond__pkg': flow_cond__pkg, 'flow_cond__closure': flow_cond__closure, 'flow_cond__iface': flow_cond__iface, 'flow_cond__field': flow_cond__field, 'flow_cond__elem': flow_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_left__mixin': flow_left__mixin, 'flow_cond__mixin': flow_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
