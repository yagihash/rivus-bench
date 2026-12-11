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
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  return r;
}

void flow_when_then__call() {
  p('fixture.dart:27:6 flow_when_then__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_when_then__generic() {
  p('fixture.dart:34:6 flow_when_then__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:5 ctxGenE');
  final int ctxSrc = ctxP;
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  return r;
}

void flow_when_then__file() {
  p('fixture.dart:56:6 flow_when_then__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_when_then__pkg() {
  p('fixture.dart:63:6 flow_when_then__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_when_then__closure() {
  p('fixture.dart:70:6 flow_when_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:73:17 func-lit');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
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
    p('fixture.dart:95:7 CtxImplE.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    return r;
  }
}

void flow_when_then__iface() {
  p('fixture.dart:110:6 flow_when_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:121:8 CtxBoxE.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    this.f = r;
  }
}

void flow_when_then__field() {
  p('fixture.dart:136:6 flow_when_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:145:11 ctxElemE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  return <int>[r];
}

void flow_when_then__elem() {
  p('fixture.dart:159:6 flow_when_then__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:167:5 ctxCallI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  return r;
}

void flow_when_guard__call() {
  p('fixture.dart:181:6 flow_when_guard__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_when_guard__generic() {
  p('fixture.dart:188:6 flow_when_guard__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:195:5 ctxGenI');
  final int ctxSrc = ctxP;
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  return r;
}

void flow_when_guard__file() {
  p('fixture.dart:210:6 flow_when_guard__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_when_guard__pkg() {
  p('fixture.dart:217:6 flow_when_guard__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_when_guard__closure() {
  p('fixture.dart:224:6 flow_when_guard__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:227:17 func-lit');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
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
    p('fixture.dart:249:7 CtxImplI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    return r;
  }
}

void flow_when_guard__iface() {
  p('fixture.dart:264:6 flow_when_guard__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:275:8 CtxBoxI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    this.f = r;
  }
}

void flow_when_guard__field() {
  p('fixture.dart:290:6 flow_when_guard__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:299:11 ctxElemI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  return <int>[r];
}

void flow_when_guard__elem() {
  p('fixture.dart:313:6 flow_when_guard__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:321:5 ctxCallC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  return r;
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
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  return r;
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
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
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
    p('fixture.dart:403:7 CtxImplC.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    return r;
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
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    this.f = r;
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
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  return <int>[r];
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
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = ctxSrc;
      default:
        break;
    }
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_when_then__mixin() {
  p('fixture.dart:493:6 flow_when_then__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:502:7 CtxMixinI.run');
    final int o = d() ? ctxSrc : -1;
    var r = 10;
    final u = 40;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    return r;
  }
}

class CtxHostI with CtxMixinI {}

void flow_when_guard__mixin() {
  p('fixture.dart:519:6 flow_when_guard__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:528:7 CtxMixinC.run');
    final int o = d() ? 30 : -1;
    var r = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when x >= 0:
        r = 20;
      default:
        break;
    }
    return r;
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

final Map<String, dynamic Function()> flowVariants = {'flow_when_then__call': flow_when_then__call, 'flow_when_then__generic': flow_when_then__generic, 'flow_when_then__file': flow_when_then__file, 'flow_when_then__pkg': flow_when_then__pkg, 'flow_when_then__closure': flow_when_then__closure, 'flow_when_then__iface': flow_when_then__iface, 'flow_when_then__field': flow_when_then__field, 'flow_when_then__elem': flow_when_then__elem, 'flow_when_guard__call': flow_when_guard__call, 'flow_when_guard__generic': flow_when_guard__generic, 'flow_when_guard__file': flow_when_guard__file, 'flow_when_guard__pkg': flow_when_guard__pkg, 'flow_when_guard__closure': flow_when_guard__closure, 'flow_when_guard__iface': flow_when_guard__iface, 'flow_when_guard__field': flow_when_guard__field, 'flow_when_guard__elem': flow_when_guard__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_when_then__mixin': flow_when_then__mixin, 'flow_when_guard__mixin': flow_when_guard__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
