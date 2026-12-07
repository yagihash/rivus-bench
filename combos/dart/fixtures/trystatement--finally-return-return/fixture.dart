import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frr_try__call(int a, int b, int e, int c) {
  p('fixture.dart:10:5 gflow_frr_try__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__call(a, b, e, c);
  sink(r);
}

void flow_frr_try__call() {
  p('fixture.dart:36:6 flow_frr_try__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int gflow_frr_try__generic(int a, int b, int e, int c) {
  p('fixture.dart:42:5 gflow_frr_try__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__generic() {
  p('fixture.dart:57:6 flow_frr_try__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:63:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__generic(a, b, e, c);
  sink(r);
}

int gflow_frr_try__closure(int a, int b, int e, int c) {
  p('fixture.dart:75:5 gflow_frr_try__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__closure() {
  p('fixture.dart:90:6 flow_frr_try__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:93:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__closure(a, b, e, c);
    sink(r);
  };
  ctxCl();
}

int gflow_frr_try__iface(int a, int b, int e, int c) {
  p('fixture.dart:106:5 gflow_frr_try__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:126:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__iface(a, b, e, c);
    sink(r);
  }
}

void flow_frr_try__iface() {
  p('fixture.dart:138:6 flow_frr_try__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int gflow_frr_try__field(int a, int b, int e, int c) {
  p('fixture.dart:145:5 gflow_frr_try__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxE {
  int f = 0;
}

void flow_frr_try__field() {
  p('fixture.dart:164:6 flow_frr_try__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__field(a, b, e, c);
  sink(r);
}

int gflow_frr_try__elem(int a, int b, int e, int c) {
  p('fixture.dart:179:5 gflow_frr_try__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__elem() {
  p('fixture.dart:194:6 flow_frr_try__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__elem(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__call(int a, int b, int e, int c) {
  p('fixture.dart:208:5 gflow_frr_cond__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:223:6 ctxCallI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__call(a, b, e, c);
  sink(r);
}

void flow_frr_cond__call() {
  p('fixture.dart:234:6 flow_frr_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int gflow_frr_cond__generic(int a, int b, int e, int c) {
  p('fixture.dart:240:5 gflow_frr_cond__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__generic() {
  p('fixture.dart:255:6 flow_frr_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:261:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__generic(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__closure(int a, int b, int e, int c) {
  p('fixture.dart:273:5 gflow_frr_cond__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__closure() {
  p('fixture.dart:288:6 flow_frr_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:291:17 func-lit');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__closure(a, b, e, c);
    sink(r);
  };
  ctxCl();
}

int gflow_frr_cond__iface(int a, int b, int e, int c) {
  p('fixture.dart:304:5 gflow_frr_cond__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:324:8 CtxImplI.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__iface(a, b, e, c);
    sink(r);
  }
}

void flow_frr_cond__iface() {
  p('fixture.dart:336:6 flow_frr_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int gflow_frr_cond__field(int a, int b, int e, int c) {
  p('fixture.dart:343:5 gflow_frr_cond__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxI {
  int f = 0;
}

void flow_frr_cond__field() {
  p('fixture.dart:362:6 flow_frr_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__field(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__elem(int a, int b, int e, int c) {
  p('fixture.dart:377:5 gflow_frr_cond__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__elem() {
  p('fixture.dart:392:6 flow_frr_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__elem(a, b, e, c);
  sink(r);
}

int gctrl_1__call(int a, int b, int e, int c) {
  p('fixture.dart:406:5 gctrl_1__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:421:6 ctxCallC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__call(a, b, e, c);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:432:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int gctrl_1__generic(int a, int b, int e, int c) {
  p('fixture.dart:438:5 gctrl_1__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__generic() {
  p('fixture.dart:453:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:459:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__generic(a, b, e, c);
  sink(r);
}

int gctrl_1__closure(int a, int b, int e, int c) {
  p('fixture.dart:471:5 gctrl_1__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__closure() {
  p('fixture.dart:486:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:489:17 func-lit');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__closure(a, b, e, c);
    sink(r);
  };
  ctxCl();
}

int gctrl_1__iface(int a, int b, int e, int c) {
  p('fixture.dart:502:5 gctrl_1__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:522:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__iface(a, b, e, c);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:534:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int gctrl_1__field(int a, int b, int e, int c) {
  p('fixture.dart:541:5 gctrl_1__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:560:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__field(a, b, e, c);
  sink(r);
}

int gctrl_1__elem(int a, int b, int e, int c) {
  p('fixture.dart:575:5 gctrl_1__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__elem() {
  p('fixture.dart:590:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__elem(a, b, e, c);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try__call': flow_frr_try__call, 'flow_frr_try__generic': flow_frr_try__generic, 'flow_frr_try__closure': flow_frr_try__closure, 'flow_frr_try__iface': flow_frr_try__iface, 'flow_frr_try__field': flow_frr_try__field, 'flow_frr_try__elem': flow_frr_try__elem, 'flow_frr_cond__call': flow_frr_cond__call, 'flow_frr_cond__generic': flow_frr_cond__generic, 'flow_frr_cond__closure': flow_frr_cond__closure, 'flow_frr_cond__iface': flow_frr_cond__iface, 'flow_frr_cond__field': flow_frr_cond__field, 'flow_frr_cond__elem': flow_frr_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
