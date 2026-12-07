import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_pass__call() {
  p('fixture.dart:27:6 flow_guard_pass__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_guard_pass__generic() {
  p('fixture.dart:33:6 flow_guard_pass__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_pass__closure() {
  p('fixture.dart:57:6 flow_guard_pass__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:60:17 func-lit');
    var x = 0;
    final c = 40;
    final u = 50;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = ctxSrc;
      case > 1:
        x = 20;
      default:
        x = 30;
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
    p('fixture.dart:84:8 CtxImplE.run');
    var x = 0;
    final c = 40;
    final u = 50;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = ctxSrc;
      case > 1:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

void flow_guard_pass__iface() {
  p('fixture.dart:102:6 flow_guard_pass__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_guard_pass__field() {
  p('fixture.dart:113:6 flow_guard_pass__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_pass__elem() {
  p('fixture.dart:134:6 flow_guard_pass__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:154:6 ctxCallI');
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_cond__call() {
  p('fixture.dart:171:6 flow_guard_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_guard_cond__generic() {
  p('fixture.dart:177:6 flow_guard_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:183:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_cond__closure() {
  p('fixture.dart:201:6 flow_guard_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:204:17 func-lit');
    var x = 0;
    final c = ctxSrc;
    final u = 50;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = 10;
      case > 1:
        x = 20;
      default:
        x = 30;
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
    p('fixture.dart:228:8 CtxImplI.run');
    var x = 0;
    final c = ctxSrc;
    final u = 50;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = 10;
      case > 1:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

void flow_guard_cond__iface() {
  p('fixture.dart:246:6 flow_guard_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_guard_cond__field() {
  p('fixture.dart:257:6 flow_guard_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_guard_cond__elem() {
  p('fixture.dart:278:6 flow_guard_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:298:6 ctxCallC');
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:315:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:321:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:327:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__closure() {
  p('fixture.dart:345:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:348:17 func-lit');
    var x = 0;
    final c = 40;
    final u = ctxSrc;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = 10;
      case > 1:
        x = 20;
      default:
        x = 30;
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
    p('fixture.dart:372:8 CtxImplC.run');
    var x = 0;
    final c = 40;
    final u = ctxSrc;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = 10;
      case > 1:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:390:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:401:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:422:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guard_pass__call': flow_guard_pass__call, 'flow_guard_pass__generic': flow_guard_pass__generic, 'flow_guard_pass__closure': flow_guard_pass__closure, 'flow_guard_pass__iface': flow_guard_pass__iface, 'flow_guard_pass__field': flow_guard_pass__field, 'flow_guard_pass__elem': flow_guard_pass__elem, 'flow_guard_cond__call': flow_guard_cond__call, 'flow_guard_cond__generic': flow_guard_cond__generic, 'flow_guard_cond__closure': flow_guard_cond__closure, 'flow_guard_cond__iface': flow_guard_cond__iface, 'flow_guard_cond__field': flow_guard_cond__field, 'flow_guard_cond__elem': flow_guard_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
