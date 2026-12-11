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
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forparts_first__call() {
  p('fixture.dart:25:6 flow_forparts_first__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_forparts_first__generic() {
  p('fixture.dart:32:6 flow_forparts_first__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forparts_first__file() {
  p('fixture.dart:52:6 flow_forparts_first__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_forparts_first__pkg() {
  p('fixture.dart:59:6 flow_forparts_first__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_forparts_first__closure() {
  p('fixture.dart:66:6 flow_forparts_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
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
    p('fixture.dart:89:7 CtxImplE.run');
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void flow_forparts_first__iface() {
  p('fixture.dart:102:6 flow_forparts_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:113:8 CtxBoxE.run');
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void flow_forparts_first__field() {
  p('fixture.dart:126:6 flow_forparts_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:135:11 ctxElemE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void flow_forparts_first__elem() {
  p('fixture.dart:147:6 flow_forparts_first__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:155:5 ctxCallI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forparts_cond__call() {
  p('fixture.dart:167:6 flow_forparts_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_forparts_cond__generic() {
  p('fixture.dart:174:6 flow_forparts_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:181:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forparts_cond__file() {
  p('fixture.dart:194:6 flow_forparts_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_forparts_cond__pkg() {
  p('fixture.dart:201:6 flow_forparts_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_forparts_cond__closure() {
  p('fixture.dart:208:6 flow_forparts_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:211:17 func-lit');
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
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
    p('fixture.dart:231:7 CtxImplI.run');
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void flow_forparts_cond__iface() {
  p('fixture.dart:244:6 flow_forparts_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:255:8 CtxBoxI.run');
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void flow_forparts_cond__field() {
  p('fixture.dart:268:6 flow_forparts_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:277:11 ctxElemI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void flow_forparts_cond__elem() {
  p('fixture.dart:289:6 flow_forparts_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:297:5 ctxCallC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:309:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:316:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:323:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:336:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:343:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:350:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:353:17 func-lit');
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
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
    p('fixture.dart:373:7 CtxImplC.run');
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:386:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:397:8 CtxBoxC.run');
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:410:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:419:11 ctxElemC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:431:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:440:7 CtxMixinE.run');
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_forparts_first__mixin() {
  p('fixture.dart:455:6 flow_forparts_first__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:464:7 CtxMixinI.run');
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_forparts_cond__mixin() {
  p('fixture.dart:479:6 flow_forparts_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:488:7 CtxMixinC.run');
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:503:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forparts_first__call': flow_forparts_first__call, 'flow_forparts_first__generic': flow_forparts_first__generic, 'flow_forparts_first__file': flow_forparts_first__file, 'flow_forparts_first__pkg': flow_forparts_first__pkg, 'flow_forparts_first__closure': flow_forparts_first__closure, 'flow_forparts_first__iface': flow_forparts_first__iface, 'flow_forparts_first__field': flow_forparts_first__field, 'flow_forparts_first__elem': flow_forparts_first__elem, 'flow_forparts_cond__call': flow_forparts_cond__call, 'flow_forparts_cond__generic': flow_forparts_cond__generic, 'flow_forparts_cond__file': flow_forparts_cond__file, 'flow_forparts_cond__pkg': flow_forparts_cond__pkg, 'flow_forparts_cond__closure': flow_forparts_cond__closure, 'flow_forparts_cond__iface': flow_forparts_cond__iface, 'flow_forparts_cond__field': flow_forparts_cond__field, 'flow_forparts_cond__elem': flow_forparts_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_forparts_first__mixin': flow_forparts_first__mixin, 'flow_forparts_cond__mixin': flow_forparts_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
