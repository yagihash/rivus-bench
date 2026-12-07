import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void flow_guarded_bind__call() {
  p('fixture.dart:22:6 flow_guarded_bind__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_guarded_bind__generic() {
  p('fixture.dart:28:6 flow_guarded_bind__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenE');
  final int ctxSrc = ctxP;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void flow_guarded_bind__closure() {
  p('fixture.dart:47:6 flow_guarded_bind__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:50:17 func-lit');
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        sink(x);
      default:
        break;
    }
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:69:8 CtxImplE.run');
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        sink(x);
      default:
        break;
    }
  }
}

void flow_guarded_bind__iface() {
  p('fixture.dart:82:6 flow_guarded_bind__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_guarded_bind__field() {
  p('fixture.dart:93:6 flow_guarded_bind__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void flow_guarded_bind__elem() {
  p('fixture.dart:109:6 flow_guarded_bind__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:124:6 ctxCallC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void ctrl_1__call() {
  p('fixture.dart:136:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:142:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:148:6 ctxGenC');
  final int ctxSrc = ctxP;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:161:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:164:17 func-lit');
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        sink(x);
      default:
        break;
    }
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:183:8 CtxImplC.run');
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        sink(x);
      default:
        break;
    }
  }
}

void ctrl_1__iface() {
  p('fixture.dart:196:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:207:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:223:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_guarded_bind__call': flow_guarded_bind__call, 'flow_guarded_bind__generic': flow_guarded_bind__generic, 'flow_guarded_bind__closure': flow_guarded_bind__closure, 'flow_guarded_bind__iface': flow_guarded_bind__iface, 'flow_guarded_bind__field': flow_guarded_bind__field, 'flow_guarded_bind__elem': flow_guarded_bind__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
