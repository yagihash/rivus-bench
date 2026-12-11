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
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return x;
}

void flow_ifcase_bound__call() {
  p('fixture.dart:25:6 flow_ifcase_bound__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_ifcase_bound__generic() {
  p('fixture.dart:32:6 flow_ifcase_bound__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return x;
}

void flow_ifcase_bound__file() {
  p('fixture.dart:52:6 flow_ifcase_bound__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_ifcase_bound__pkg() {
  p('fixture.dart:59:6 flow_ifcase_bound__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_ifcase_bound__closure() {
  p('fixture.dart:66:6 flow_ifcase_bound__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    final a = ctxSrc;
    var x = 20;
    final c = 30;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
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
    final a = ctxSrc;
    var x = 20;
    final c = 30;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    return x;
  }
}

void flow_ifcase_bound__iface() {
  p('fixture.dart:102:6 flow_ifcase_bound__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:113:8 CtxBoxE.run');
    final a = ctxSrc;
    var x = 20;
    final c = 30;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    this.f = x;
  }
}

void flow_ifcase_bound__field() {
  p('fixture.dart:126:6 flow_ifcase_bound__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:135:11 ctxElemE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return <int>[x];
}

void flow_ifcase_bound__elem() {
  p('fixture.dart:147:6 flow_ifcase_bound__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:155:5 ctxCallI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return x;
}

void flow_ifcase_cond__call() {
  p('fixture.dart:167:6 flow_ifcase_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_ifcase_cond__generic() {
  p('fixture.dart:174:6 flow_ifcase_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:181:5 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return x;
}

void flow_ifcase_cond__file() {
  p('fixture.dart:194:6 flow_ifcase_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_ifcase_cond__pkg() {
  p('fixture.dart:201:6 flow_ifcase_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_ifcase_cond__closure() {
  p('fixture.dart:208:6 flow_ifcase_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:211:17 func-lit');
    final a = 10;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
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
    final a = 10;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    return x;
  }
}

void flow_ifcase_cond__iface() {
  p('fixture.dart:244:6 flow_ifcase_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:255:8 CtxBoxI.run');
    final a = 10;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    this.f = x;
  }
}

void flow_ifcase_cond__field() {
  p('fixture.dart:268:6 flow_ifcase_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:277:11 ctxElemI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  return <int>[x];
}

void flow_ifcase_cond__elem() {
  p('fixture.dart:289:6 flow_ifcase_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:297:5 ctxCallC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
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
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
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
    final a = 10;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    if (a case final n when c >= 0 && d()) {
      x = n;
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
    final a = 10;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    if (a case final n when c >= 0 && d()) {
      x = n;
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
    final a = 10;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    if (a case final n when c >= 0 && d()) {
      x = n;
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
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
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
    final a = ctxSrc;
    var x = 20;
    final c = 30;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_ifcase_bound__mixin() {
  p('fixture.dart:455:6 flow_ifcase_bound__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:464:7 CtxMixinI.run');
    final a = 10;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    if (a case final n when c >= 0 && d()) {
      x = n;
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_ifcase_cond__mixin() {
  p('fixture.dart:479:6 flow_ifcase_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:488:7 CtxMixinC.run');
    final a = 10;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    if (a case final n when c >= 0 && d()) {
      x = n;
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

final Map<String, dynamic Function()> flowVariants = {'flow_ifcase_bound__call': flow_ifcase_bound__call, 'flow_ifcase_bound__generic': flow_ifcase_bound__generic, 'flow_ifcase_bound__file': flow_ifcase_bound__file, 'flow_ifcase_bound__pkg': flow_ifcase_bound__pkg, 'flow_ifcase_bound__closure': flow_ifcase_bound__closure, 'flow_ifcase_bound__iface': flow_ifcase_bound__iface, 'flow_ifcase_bound__field': flow_ifcase_bound__field, 'flow_ifcase_bound__elem': flow_ifcase_bound__elem, 'flow_ifcase_cond__call': flow_ifcase_cond__call, 'flow_ifcase_cond__generic': flow_ifcase_cond__generic, 'flow_ifcase_cond__file': flow_ifcase_cond__file, 'flow_ifcase_cond__pkg': flow_ifcase_cond__pkg, 'flow_ifcase_cond__closure': flow_ifcase_cond__closure, 'flow_ifcase_cond__iface': flow_ifcase_cond__iface, 'flow_ifcase_cond__field': flow_ifcase_cond__field, 'flow_ifcase_cond__elem': flow_ifcase_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_ifcase_bound__mixin': flow_ifcase_bound__mixin, 'flow_ifcase_cond__mixin': flow_ifcase_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
