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
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  return x;
}

void flow_for3_body__call() {
  p('fixture.dart:24:6 flow_for3_body__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_for3_body__generic() {
  p('fixture.dart:31:6 flow_for3_body__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  return x;
}

void flow_for3_body__file() {
  p('fixture.dart:50:6 flow_for3_body__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_for3_body__pkg() {
  p('fixture.dart:57:6 flow_for3_body__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_for3_body__closure() {
  p('fixture.dart:64:6 flow_for3_body__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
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
    p('fixture.dart:86:7 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    return x;
  }
}

void flow_for3_body__iface() {
  p('fixture.dart:98:6 flow_for3_body__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    this.f = x;
  }
}

void flow_for3_body__field() {
  p('fixture.dart:121:6 flow_for3_body__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:130:11 ctxElemE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  return <int>[x];
}

void flow_for3_body__elem() {
  p('fixture.dart:141:6 flow_for3_body__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:149:5 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  return x;
}

void flow_for3_cond__call() {
  p('fixture.dart:160:6 flow_for3_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_for3_cond__generic() {
  p('fixture.dart:167:6 flow_for3_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:174:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  return x;
}

void flow_for3_cond__file() {
  p('fixture.dart:186:6 flow_for3_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_for3_cond__pkg() {
  p('fixture.dart:193:6 flow_for3_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_for3_cond__closure() {
  p('fixture.dart:200:6 flow_for3_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:203:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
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
    p('fixture.dart:222:7 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    return x;
  }
}

void flow_for3_cond__iface() {
  p('fixture.dart:234:6 flow_for3_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:245:8 CtxBoxI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    this.f = x;
  }
}

void flow_for3_cond__field() {
  p('fixture.dart:257:6 flow_for3_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:266:11 ctxElemI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  return <int>[x];
}

void flow_for3_cond__elem() {
  p('fixture.dart:277:6 flow_for3_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:285:5 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:296:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:303:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:310:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:322:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:329:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:336:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:339:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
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
    p('fixture.dart:358:7 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:370:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:381:8 CtxBoxC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:393:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:402:11 ctxElemC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:413:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:422:7 CtxMixinE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = ctxSrc;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_for3_body__mixin() {
  p('fixture.dart:436:6 flow_for3_body__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:445:7 CtxMixinI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_for3_cond__mixin() {
  p('fixture.dart:459:6 flow_for3_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:468:7 CtxMixinC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2 && c >= 0 && d(); i++) {
      x = 20;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:482:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for3_body__call': flow_for3_body__call, 'flow_for3_body__generic': flow_for3_body__generic, 'flow_for3_body__file': flow_for3_body__file, 'flow_for3_body__pkg': flow_for3_body__pkg, 'flow_for3_body__closure': flow_for3_body__closure, 'flow_for3_body__iface': flow_for3_body__iface, 'flow_for3_body__field': flow_for3_body__field, 'flow_for3_body__elem': flow_for3_body__elem, 'flow_for3_cond__call': flow_for3_cond__call, 'flow_for3_cond__generic': flow_for3_cond__generic, 'flow_for3_cond__file': flow_for3_cond__file, 'flow_for3_cond__pkg': flow_for3_cond__pkg, 'flow_for3_cond__closure': flow_for3_cond__closure, 'flow_for3_cond__iface': flow_for3_cond__iface, 'flow_for3_cond__field': flow_for3_cond__field, 'flow_for3_cond__elem': flow_for3_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_for3_body__mixin': flow_for3_body__mixin, 'flow_for3_cond__mixin': flow_for3_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
