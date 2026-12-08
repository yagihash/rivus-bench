import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  return x;
}

void flow_caseclause_then__call() {
  p('fixture.dart:24:6 flow_caseclause_then__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_caseclause_then__generic() {
  p('fixture.dart:31:6 flow_caseclause_then__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:5 ctxGenE');
  final int ctxSrc = ctxP;
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  return x;
}

void flow_caseclause_then__closure() {
  p('fixture.dart:53:6 flow_caseclause_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:56:17 func-lit');
    int x;
    final s = 30;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = ctxSrc;
    } else {
      x = 20;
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
    p('fixture.dart:78:7 CtxImplE.run');
    int x;
    final s = 30;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = ctxSrc;
    } else {
      x = 20;
    }
    return x;
  }
}

void flow_caseclause_then__iface() {
  p('fixture.dart:93:6 flow_caseclause_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:104:8 CtxBoxE.run');
    int x;
    final s = 30;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = ctxSrc;
    } else {
      x = 20;
    }
    this.f = x;
  }
}

void flow_caseclause_then__field() {
  p('fixture.dart:119:6 flow_caseclause_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:128:11 ctxElemE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  return <int>[x];
}

void flow_caseclause_then__elem() {
  p('fixture.dart:142:6 flow_caseclause_then__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:150:5 ctxCallI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  return x;
}

void flow_caseclause_scrutinee__call() {
  p('fixture.dart:164:6 flow_caseclause_scrutinee__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_caseclause_scrutinee__generic() {
  p('fixture.dart:171:6 flow_caseclause_scrutinee__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:178:5 ctxGenI');
  final int ctxSrc = ctxP;
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  return x;
}

void flow_caseclause_scrutinee__closure() {
  p('fixture.dart:193:6 flow_caseclause_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:196:17 func-lit');
    int x;
    final s = ctxSrc;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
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
    p('fixture.dart:218:7 CtxImplI.run');
    int x;
    final s = ctxSrc;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    return x;
  }
}

void flow_caseclause_scrutinee__iface() {
  p('fixture.dart:233:6 flow_caseclause_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:244:8 CtxBoxI.run');
    int x;
    final s = ctxSrc;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    this.f = x;
  }
}

void flow_caseclause_scrutinee__field() {
  p('fixture.dart:259:6 flow_caseclause_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:268:11 ctxElemI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  return <int>[x];
}

void flow_caseclause_scrutinee__elem() {
  p('fixture.dart:282:6 flow_caseclause_scrutinee__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:290:5 ctxCallC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:304:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:311:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:318:5 ctxGenC');
  final int ctxSrc = ctxP;
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:333:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:336:17 func-lit');
    int x;
    final s = 30;
    final u = ctxSrc;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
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
    int x;
    final s = 30;
    final u = ctxSrc;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:373:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:384:8 CtxBoxC.run');
    int x;
    final s = 30;
    final u = ctxSrc;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:399:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:408:11 ctxElemC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:422:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_caseclause_then__call': flow_caseclause_then__call, 'flow_caseclause_then__generic': flow_caseclause_then__generic, 'flow_caseclause_then__closure': flow_caseclause_then__closure, 'flow_caseclause_then__iface': flow_caseclause_then__iface, 'flow_caseclause_then__field': flow_caseclause_then__field, 'flow_caseclause_then__elem': flow_caseclause_then__elem, 'flow_caseclause_scrutinee__call': flow_caseclause_scrutinee__call, 'flow_caseclause_scrutinee__generic': flow_caseclause_scrutinee__generic, 'flow_caseclause_scrutinee__closure': flow_caseclause_scrutinee__closure, 'flow_caseclause_scrutinee__iface': flow_caseclause_scrutinee__iface, 'flow_caseclause_scrutinee__field': flow_caseclause_scrutinee__field, 'flow_caseclause_scrutinee__elem': flow_caseclause_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
