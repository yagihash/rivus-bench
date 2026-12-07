import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

void flow_caseclause_then__call() {
  p('fixture.dart:24:6 flow_caseclause_then__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_caseclause_then__generic() {
  p('fixture.dart:30:6 flow_caseclause_then__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:6 ctxGenE');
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
  sink(x);
}

void flow_caseclause_then__closure() {
  p('fixture.dart:51:6 flow_caseclause_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:54:17 func-lit');
    int x;
    final s = 30;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = ctxSrc;
    } else {
      x = 20;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:75:8 CtxImplE.run');
    int x;
    final s = 30;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = ctxSrc;
    } else {
      x = 20;
    }
    sink(x);
  }
}

void flow_caseclause_then__iface() {
  p('fixture.dart:90:6 flow_caseclause_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_caseclause_then__field() {
  p('fixture.dart:101:6 flow_caseclause_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

void flow_caseclause_then__elem() {
  p('fixture.dart:119:6 flow_caseclause_then__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:136:6 ctxCallI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void flow_caseclause_scrutinee__call() {
  p('fixture.dart:150:6 flow_caseclause_scrutinee__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_caseclause_scrutinee__generic() {
  p('fixture.dart:156:6 flow_caseclause_scrutinee__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:162:6 ctxGenI');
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
  sink(x);
}

void flow_caseclause_scrutinee__closure() {
  p('fixture.dart:177:6 flow_caseclause_scrutinee__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:180:17 func-lit');
    int x;
    final s = ctxSrc;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:201:8 CtxImplI.run');
    int x;
    final s = ctxSrc;
    final u = 40;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    sink(x);
  }
}

void flow_caseclause_scrutinee__iface() {
  p('fixture.dart:216:6 flow_caseclause_scrutinee__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_caseclause_scrutinee__field() {
  p('fixture.dart:227:6 flow_caseclause_scrutinee__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void flow_caseclause_scrutinee__elem() {
  p('fixture.dart:245:6 flow_caseclause_scrutinee__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:262:6 ctxCallC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:276:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:282:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:288:6 ctxGenC');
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
  sink(x);
}

void ctrl_1__closure() {
  p('fixture.dart:303:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:306:17 func-lit');
    int x;
    final s = 30;
    final u = ctxSrc;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:327:8 CtxImplC.run');
    int x;
    final s = 30;
    final u = ctxSrc;
    final v = d() ? s : 0;
    if (v case > 0) {
      x = 10;
    } else {
      x = 20;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:342:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:353:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:371:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_caseclause_then__call': flow_caseclause_then__call, 'flow_caseclause_then__generic': flow_caseclause_then__generic, 'flow_caseclause_then__closure': flow_caseclause_then__closure, 'flow_caseclause_then__iface': flow_caseclause_then__iface, 'flow_caseclause_then__field': flow_caseclause_then__field, 'flow_caseclause_then__elem': flow_caseclause_then__elem, 'flow_caseclause_scrutinee__call': flow_caseclause_scrutinee__call, 'flow_caseclause_scrutinee__generic': flow_caseclause_scrutinee__generic, 'flow_caseclause_scrutinee__closure': flow_caseclause_scrutinee__closure, 'flow_caseclause_scrutinee__iface': flow_caseclause_scrutinee__iface, 'flow_caseclause_scrutinee__field': flow_caseclause_scrutinee__field, 'flow_caseclause_scrutinee__elem': flow_caseclause_scrutinee__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
