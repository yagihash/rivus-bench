import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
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
  p('fixture.dart:27:6 flow_patcase_or__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_patcase_or__generic() {
  p('fixture.dart:34:6 flow_patcase_or__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:41:5 ctxGenE');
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

void flow_patcase_or__closure() {
  p('fixture.dart:59:6 flow_patcase_or__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:62:17 func-lit');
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
    p('fixture.dart:87:7 CtxImplE.run');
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
  p('fixture.dart:105:6 flow_patcase_or__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:116:8 CtxBoxE.run');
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
  p('fixture.dart:134:6 flow_patcase_or__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:143:11 ctxElemE');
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
  p('fixture.dart:160:6 flow_patcase_or__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:168:5 ctxCallI');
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
  p('fixture.dart:185:6 flow_patcase_scrutinee__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_patcase_scrutinee__generic() {
  p('fixture.dart:192:6 flow_patcase_scrutinee__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:199:5 ctxGenI');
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

void flow_patcase_scrutinee__closure() {
  p('fixture.dart:217:6 flow_patcase_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:220:17 func-lit');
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
    p('fixture.dart:245:7 CtxImplI.run');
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
  p('fixture.dart:263:6 flow_patcase_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:274:8 CtxBoxI.run');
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
  p('fixture.dart:292:6 flow_patcase_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:301:11 ctxElemI');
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
  p('fixture.dart:318:6 flow_patcase_scrutinee__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:326:5 ctxCallC');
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
  p('fixture.dart:343:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:350:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:357:5 ctxGenC');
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

void ctrl_1__closure() {
  p('fixture.dart:375:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:378:17 func-lit');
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
    p('fixture.dart:403:7 CtxImplC.run');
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
  p('fixture.dart:421:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:432:8 CtxBoxC.run');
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
  p('fixture.dart:450:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:459:11 ctxElemC');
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
  p('fixture.dart:476:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patcase_or__call': flow_patcase_or__call, 'flow_patcase_or__generic': flow_patcase_or__generic, 'flow_patcase_or__closure': flow_patcase_or__closure, 'flow_patcase_or__iface': flow_patcase_or__iface, 'flow_patcase_or__field': flow_patcase_or__field, 'flow_patcase_or__elem': flow_patcase_or__elem, 'flow_patcase_scrutinee__call': flow_patcase_scrutinee__call, 'flow_patcase_scrutinee__generic': flow_patcase_scrutinee__generic, 'flow_patcase_scrutinee__closure': flow_patcase_scrutinee__closure, 'flow_patcase_scrutinee__iface': flow_patcase_scrutinee__iface, 'flow_patcase_scrutinee__field': flow_patcase_scrutinee__field, 'flow_patcase_scrutinee__elem': flow_patcase_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
