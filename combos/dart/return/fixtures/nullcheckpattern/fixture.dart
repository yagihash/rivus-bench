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
  final int? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  return r;
}

void flow_nullchk_then__call() {
  p('fixture.dart:24:6 flow_nullchk_then__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_nullchk_then__generic() {
  p('fixture.dart:31:6 flow_nullchk_then__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:5 ctxGenE');
  final int ctxSrc = ctxP;
  final int? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  return r;
}

void flow_nullchk_then__file() {
  p('fixture.dart:50:6 flow_nullchk_then__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_nullchk_then__pkg() {
  p('fixture.dart:57:6 flow_nullchk_then__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_nullchk_then__closure() {
  p('fixture.dart:64:6 flow_nullchk_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final int? o = (30 >= 0 && d()) ? ctxSrc : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    return r;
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
    final int? o = (30 >= 0 && d()) ? ctxSrc : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    return r;
  }
}

void flow_nullchk_then__iface() {
  p('fixture.dart:98:6 flow_nullchk_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxE.run');
    final int? o = (30 >= 0 && d()) ? ctxSrc : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    this.f = r;
  }
}

void flow_nullchk_then__field() {
  p('fixture.dart:121:6 flow_nullchk_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:130:11 ctxElemE');
  final int? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  return <int>[r];
}

void flow_nullchk_then__elem() {
  p('fixture.dart:141:6 flow_nullchk_then__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:149:5 ctxCallI');
  final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  return r;
}

void flow_nullchk_decide__call() {
  p('fixture.dart:160:6 flow_nullchk_decide__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_nullchk_decide__generic() {
  p('fixture.dart:167:6 flow_nullchk_decide__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:174:5 ctxGenI');
  final int ctxSrc = ctxP;
  final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  return r;
}

void flow_nullchk_decide__file() {
  p('fixture.dart:186:6 flow_nullchk_decide__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_nullchk_decide__pkg() {
  p('fixture.dart:193:6 flow_nullchk_decide__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_nullchk_decide__closure() {
  p('fixture.dart:200:6 flow_nullchk_decide__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:203:17 func-lit');
    final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    return r;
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
    final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    return r;
  }
}

void flow_nullchk_decide__iface() {
  p('fixture.dart:234:6 flow_nullchk_decide__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:245:8 CtxBoxI.run');
    final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    this.f = r;
  }
}

void flow_nullchk_decide__field() {
  p('fixture.dart:257:6 flow_nullchk_decide__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:266:11 ctxElemI');
  final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  return <int>[r];
}

void flow_nullchk_decide__elem() {
  p('fixture.dart:277:6 flow_nullchk_decide__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:285:5 ctxCallC');
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  return r;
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
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  return r;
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
    final int? o = (30 >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = ctxSrc;
    if (o case var x?) {
      r = x;
    }
    return r;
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
    final int? o = (30 >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = ctxSrc;
    if (o case var x?) {
      r = x;
    }
    return r;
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
    final int? o = (30 >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = ctxSrc;
    if (o case var x?) {
      r = x;
    }
    this.f = r;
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
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  return <int>[r];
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
    final int? o = (30 >= 0 && d()) ? ctxSrc : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_nullchk_then__mixin() {
  p('fixture.dart:436:6 flow_nullchk_then__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:445:7 CtxMixinI.run');
    final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_nullchk_decide__mixin() {
  p('fixture.dart:459:6 flow_nullchk_decide__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:468:7 CtxMixinC.run');
    final int? o = (30 >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = ctxSrc;
    if (o case var x?) {
      r = x;
    }
    return r;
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

final Map<String, dynamic Function()> flowVariants = {'flow_nullchk_then__call': flow_nullchk_then__call, 'flow_nullchk_then__generic': flow_nullchk_then__generic, 'flow_nullchk_then__file': flow_nullchk_then__file, 'flow_nullchk_then__pkg': flow_nullchk_then__pkg, 'flow_nullchk_then__closure': flow_nullchk_then__closure, 'flow_nullchk_then__iface': flow_nullchk_then__iface, 'flow_nullchk_then__field': flow_nullchk_then__field, 'flow_nullchk_then__elem': flow_nullchk_then__elem, 'flow_nullchk_decide__call': flow_nullchk_decide__call, 'flow_nullchk_decide__generic': flow_nullchk_decide__generic, 'flow_nullchk_decide__file': flow_nullchk_decide__file, 'flow_nullchk_decide__pkg': flow_nullchk_decide__pkg, 'flow_nullchk_decide__closure': flow_nullchk_decide__closure, 'flow_nullchk_decide__iface': flow_nullchk_decide__iface, 'flow_nullchk_decide__field': flow_nullchk_decide__field, 'flow_nullchk_decide__elem': flow_nullchk_decide__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_nullchk_then__mixin': flow_nullchk_then__mixin, 'flow_nullchk_decide__mixin': flow_nullchk_decide__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
