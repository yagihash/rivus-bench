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
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

void flow_patcase_or__call() {
  p('fixture.dart:30:6 flow_patcase_or__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_patcase_or__generic() {
  p('fixture.dart:37:6 flow_patcase_or__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

void flow_patcase_or__file() {
  p('fixture.dart:62:6 flow_patcase_or__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_patcase_or__pkg() {
  p('fixture.dart:69:6 flow_patcase_or__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_patcase_or__closure() {
  p('fixture.dart:76:6 flow_patcase_or__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:79:17 func-lit');
    var x = 0;
    final s = 40;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = ctxSrc;
      case > 5:
        x = 20;
      default:
        x = 30;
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
    p('fixture.dart:104:7 CtxImplE.run');
    var x = 0;
    final s = 40;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = ctxSrc;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

void flow_patcase_or__iface() {
  p('fixture.dart:122:6 flow_patcase_or__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:133:8 CtxBoxE.run');
    var x = 0;
    final s = 40;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = ctxSrc;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    this.f = x;
  }
}

void flow_patcase_or__field() {
  p('fixture.dart:151:6 flow_patcase_or__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:160:11 ctxElemE');
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return <int>[x];
}

void flow_patcase_or__elem() {
  p('fixture.dart:177:6 flow_patcase_or__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:185:5 ctxCallI');
  var x = 0;
  final s = ctxSrc;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

void flow_patcase_scrutinee__call() {
  p('fixture.dart:202:6 flow_patcase_scrutinee__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_patcase_scrutinee__generic() {
  p('fixture.dart:209:6 flow_patcase_scrutinee__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:216:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = ctxSrc;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

void flow_patcase_scrutinee__file() {
  p('fixture.dart:234:6 flow_patcase_scrutinee__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_patcase_scrutinee__pkg() {
  p('fixture.dart:241:6 flow_patcase_scrutinee__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_patcase_scrutinee__closure() {
  p('fixture.dart:248:6 flow_patcase_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:251:17 func-lit');
    var x = 0;
    final s = ctxSrc;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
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
    p('fixture.dart:276:7 CtxImplI.run');
    var x = 0;
    final s = ctxSrc;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

void flow_patcase_scrutinee__iface() {
  p('fixture.dart:294:6 flow_patcase_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:305:8 CtxBoxI.run');
    var x = 0;
    final s = ctxSrc;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    this.f = x;
  }
}

void flow_patcase_scrutinee__field() {
  p('fixture.dart:323:6 flow_patcase_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:332:11 ctxElemI');
  var x = 0;
  final s = ctxSrc;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return <int>[x];
}

void flow_patcase_scrutinee__elem() {
  p('fixture.dart:349:6 flow_patcase_scrutinee__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:357:5 ctxCallC');
  var x = 0;
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:374:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:381:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:388:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 0;
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:406:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:413:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:420:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:423:17 func-lit');
    var x = 0;
    final s = 40;
    final u = ctxSrc;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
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
    p('fixture.dart:448:7 CtxImplC.run');
    var x = 0;
    final s = 40;
    final u = ctxSrc;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:466:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:477:8 CtxBoxC.run');
    var x = 0;
    final s = 40;
    final u = ctxSrc;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:495:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:504:11 ctxElemC');
  var x = 0;
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:521:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:530:7 CtxMixinE.run');
    var x = 0;
    final s = 40;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = ctxSrc;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_patcase_or__mixin() {
  p('fixture.dart:550:6 flow_patcase_or__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:559:7 CtxMixinI.run');
    var x = 0;
    final s = ctxSrc;
    final u = 50;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_patcase_scrutinee__mixin() {
  p('fixture.dart:579:6 flow_patcase_scrutinee__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:588:7 CtxMixinC.run');
    var x = 0;
    final s = 40;
    final u = ctxSrc;
    final v = d() ? s : (d() ? 2 : 0);
    switch (v) {
      case 1 || 2:
        x = 10;
      case > 5:
        x = 20;
      default:
        x = 30;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:608:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patcase_or__call': flow_patcase_or__call, 'flow_patcase_or__generic': flow_patcase_or__generic, 'flow_patcase_or__file': flow_patcase_or__file, 'flow_patcase_or__pkg': flow_patcase_or__pkg, 'flow_patcase_or__closure': flow_patcase_or__closure, 'flow_patcase_or__iface': flow_patcase_or__iface, 'flow_patcase_or__field': flow_patcase_or__field, 'flow_patcase_or__elem': flow_patcase_or__elem, 'flow_patcase_scrutinee__call': flow_patcase_scrutinee__call, 'flow_patcase_scrutinee__generic': flow_patcase_scrutinee__generic, 'flow_patcase_scrutinee__file': flow_patcase_scrutinee__file, 'flow_patcase_scrutinee__pkg': flow_patcase_scrutinee__pkg, 'flow_patcase_scrutinee__closure': flow_patcase_scrutinee__closure, 'flow_patcase_scrutinee__iface': flow_patcase_scrutinee__iface, 'flow_patcase_scrutinee__field': flow_patcase_scrutinee__field, 'flow_patcase_scrutinee__elem': flow_patcase_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_patcase_or__mixin': flow_patcase_or__mixin, 'flow_patcase_scrutinee__mixin': flow_patcase_scrutinee__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
