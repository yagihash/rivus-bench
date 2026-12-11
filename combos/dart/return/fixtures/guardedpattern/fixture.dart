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
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

void flow_guarded_bind__call() {
  p('fixture.dart:27:6 flow_guarded_bind__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_guarded_bind__generic() {
  p('fixture.dart:34:6 flow_guarded_bind__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:5 ctxGenE');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

void flow_guarded_bind__file() {
  p('fixture.dart:56:6 flow_guarded_bind__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_guarded_bind__pkg() {
  p('fixture.dart:63:6 flow_guarded_bind__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_guarded_bind__closure() {
  p('fixture.dart:70:6 flow_guarded_bind__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:73:17 func-lit');
    var ctxRes = 0;
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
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
    var ctxRes = 0;
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  }
}

void flow_guarded_bind__iface() {
  p('fixture.dart:110:6 flow_guarded_bind__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:121:8 CtxBoxE.run');
    var ctxRes = 0;
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    this.f = ctxRes;
  }
}

void flow_guarded_bind__field() {
  p('fixture.dart:136:6 flow_guarded_bind__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:145:11 ctxElemE');
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return <int>[ctxRes];
}

void flow_guarded_bind__elem() {
  p('fixture.dart:159:6 flow_guarded_bind__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:167:5 ctxCallC');
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

void ctrl_1__call() {
  p('fixture.dart:181:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:188:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:195:5 ctxGenC');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

void ctrl_1__file() {
  p('fixture.dart:210:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:217:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:224:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:227:17 func-lit');
    var ctxRes = 0;
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:249:7 CtxImplC.run');
    var ctxRes = 0;
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:264:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:275:8 CtxBoxC.run');
    var ctxRes = 0;
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    this.f = ctxRes;
  }
}

void ctrl_1__field() {
  p('fixture.dart:290:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:299:11 ctxElemC');
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return <int>[ctxRes];
}

void ctrl_1__elem() {
  p('fixture.dart:313:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:322:7 CtxMixinE.run');
    var ctxRes = 0;
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  }
}

class CtxHostE with CtxMixinE {}

void flow_guarded_bind__mixin() {
  p('fixture.dart:339:6 flow_guarded_bind__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:348:7 CtxMixinC.run');
    var ctxRes = 0;
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:365:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guarded_bind__call': flow_guarded_bind__call, 'flow_guarded_bind__generic': flow_guarded_bind__generic, 'flow_guarded_bind__file': flow_guarded_bind__file, 'flow_guarded_bind__pkg': flow_guarded_bind__pkg, 'flow_guarded_bind__closure': flow_guarded_bind__closure, 'flow_guarded_bind__iface': flow_guarded_bind__iface, 'flow_guarded_bind__field': flow_guarded_bind__field, 'flow_guarded_bind__elem': flow_guarded_bind__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_guarded_bind__mixin': flow_guarded_bind__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
