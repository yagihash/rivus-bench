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
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forpat_first__call() {
  p('fixture.dart:27:6 flow_forpat_first__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_forpat_first__generic() {
  p('fixture.dart:34:6 flow_forpat_first__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forpat_first__file() {
  p('fixture.dart:56:6 flow_forpat_first__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_forpat_first__pkg() {
  p('fixture.dart:63:6 flow_forpat_first__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_forpat_first__closure() {
  p('fixture.dart:70:6 flow_forpat_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:73:17 func-lit');
    var x = 30;
    final a = ctxSrc;
    final b = 20;
    final c = 40;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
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
    p('fixture.dart:95:7 CtxImplE.run');
    var x = 30;
    final a = ctxSrc;
    final b = 20;
    final c = 40;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void flow_forpat_first__iface() {
  p('fixture.dart:110:6 flow_forpat_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:121:8 CtxBoxE.run');
    var x = 30;
    final a = ctxSrc;
    final b = 20;
    final c = 40;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void flow_forpat_first__field() {
  p('fixture.dart:136:6 flow_forpat_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:145:11 ctxElemE');
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void flow_forpat_first__elem() {
  p('fixture.dart:159:6 flow_forpat_first__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:167:5 ctxCallI');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forpat_cond__call() {
  p('fixture.dart:181:6 flow_forpat_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_forpat_cond__generic() {
  p('fixture.dart:188:6 flow_forpat_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:195:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forpat_cond__file() {
  p('fixture.dart:210:6 flow_forpat_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_forpat_cond__pkg() {
  p('fixture.dart:217:6 flow_forpat_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_forpat_cond__closure() {
  p('fixture.dart:224:6 flow_forpat_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:227:17 func-lit');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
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
    p('fixture.dart:249:7 CtxImplI.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void flow_forpat_cond__iface() {
  p('fixture.dart:264:6 flow_forpat_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:275:8 CtxBoxI.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void flow_forpat_cond__field() {
  p('fixture.dart:290:6 flow_forpat_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:299:11 ctxElemI');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void flow_forpat_cond__elem() {
  p('fixture.dart:313:6 flow_forpat_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:321:5 ctxCallC');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:335:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:342:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:349:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:364:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:371:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:378:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:381:17 func-lit');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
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
    p('fixture.dart:403:7 CtxImplC.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:418:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:429:8 CtxBoxC.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:444:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:453:11 ctxElemC');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:467:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:476:7 CtxMixinE.run');
    var x = 30;
    final a = ctxSrc;
    final b = 20;
    final c = 40;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_forpat_first__mixin() {
  p('fixture.dart:493:6 flow_forpat_first__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:502:7 CtxMixinI.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 50;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_forpat_cond__mixin() {
  p('fixture.dart:519:6 flow_forpat_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:528:7 CtxMixinC.run');
    var x = 30;
    final a = 10;
    final b = 20;
    final c = 40;
    final u = ctxSrc;
    for (var (i, j) = (a, b); c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:545:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forpat_first__call': flow_forpat_first__call, 'flow_forpat_first__generic': flow_forpat_first__generic, 'flow_forpat_first__file': flow_forpat_first__file, 'flow_forpat_first__pkg': flow_forpat_first__pkg, 'flow_forpat_first__closure': flow_forpat_first__closure, 'flow_forpat_first__iface': flow_forpat_first__iface, 'flow_forpat_first__field': flow_forpat_first__field, 'flow_forpat_first__elem': flow_forpat_first__elem, 'flow_forpat_cond__call': flow_forpat_cond__call, 'flow_forpat_cond__generic': flow_forpat_cond__generic, 'flow_forpat_cond__file': flow_forpat_cond__file, 'flow_forpat_cond__pkg': flow_forpat_cond__pkg, 'flow_forpat_cond__closure': flow_forpat_cond__closure, 'flow_forpat_cond__iface': flow_forpat_cond__iface, 'flow_forpat_cond__field': flow_forpat_cond__field, 'flow_forpat_cond__elem': flow_forpat_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_forpat_first__mixin': flow_forpat_first__mixin, 'flow_forpat_cond__mixin': flow_forpat_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
