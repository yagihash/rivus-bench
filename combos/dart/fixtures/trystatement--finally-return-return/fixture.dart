import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frr_try__call(int a, int b, int e, int c) {
  p('fixture.dart:13:5 gflow_frr_try__call');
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
  p('fixture.dart:28:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__call(a, b, e, c);
  sink(r);
}

void flow_frr_try__call() {
  p('fixture.dart:39:6 flow_frr_try__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int gflow_frr_try__generic(int a, int b, int e, int c) {
  p('fixture.dart:45:5 gflow_frr_try__generic');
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
  p('fixture.dart:60:6 flow_frr_try__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:66:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__generic(a, b, e, c);
  sink(r);
}

int gflow_frr_try__file(int a, int b, int e, int c) {
  p('fixture.dart:78:5 gflow_frr_try__file');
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

void flow_frr_try__file() {
  p('fixture.dart:93:6 flow_frr_try__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_frr_try__pkg() {
  p('fixture.dart:99:6 flow_frr_try__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int gflow_frr_try__closure(int a, int b, int e, int c) {
  p('fixture.dart:105:5 gflow_frr_try__closure');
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
  p('fixture.dart:120:6 flow_frr_try__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:123:17 func-lit');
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
  p('fixture.dart:136:5 gflow_frr_try__iface');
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
    p('fixture.dart:156:8 CtxImplE.run');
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
  p('fixture.dart:168:6 flow_frr_try__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int gflow_frr_try__field(int a, int b, int e, int c) {
  p('fixture.dart:175:5 gflow_frr_try__field');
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
  p('fixture.dart:194:6 flow_frr_try__field');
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
  p('fixture.dart:209:5 gflow_frr_try__elem');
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
  p('fixture.dart:224:6 flow_frr_try__elem');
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
  p('fixture.dart:238:5 gflow_frr_cond__call');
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
  p('fixture.dart:253:6 ctxCallI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__call(a, b, e, c);
  sink(r);
}

void flow_frr_cond__call() {
  p('fixture.dart:264:6 flow_frr_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int gflow_frr_cond__generic(int a, int b, int e, int c) {
  p('fixture.dart:270:5 gflow_frr_cond__generic');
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
  p('fixture.dart:285:6 flow_frr_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:291:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__generic(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__file(int a, int b, int e, int c) {
  p('fixture.dart:303:5 gflow_frr_cond__file');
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

void flow_frr_cond__file() {
  p('fixture.dart:318:6 flow_frr_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_frr_cond__pkg() {
  p('fixture.dart:324:6 flow_frr_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

int gflow_frr_cond__closure(int a, int b, int e, int c) {
  p('fixture.dart:330:5 gflow_frr_cond__closure');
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
  p('fixture.dart:345:6 flow_frr_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:348:17 func-lit');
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
  p('fixture.dart:361:5 gflow_frr_cond__iface');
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
    p('fixture.dart:381:8 CtxImplI.run');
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
  p('fixture.dart:393:6 flow_frr_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int gflow_frr_cond__field(int a, int b, int e, int c) {
  p('fixture.dart:400:5 gflow_frr_cond__field');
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
  p('fixture.dart:419:6 flow_frr_cond__field');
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
  p('fixture.dart:434:5 gflow_frr_cond__elem');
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
  p('fixture.dart:449:6 flow_frr_cond__elem');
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
  p('fixture.dart:463:5 gctrl_1__call');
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
  p('fixture.dart:478:6 ctxCallC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__call(a, b, e, c);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:489:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int gctrl_1__generic(int a, int b, int e, int c) {
  p('fixture.dart:495:5 gctrl_1__generic');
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
  p('fixture.dart:510:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:516:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__generic(a, b, e, c);
  sink(r);
}

int gctrl_1__file(int a, int b, int e, int c) {
  p('fixture.dart:528:5 gctrl_1__file');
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

void ctrl_1__file() {
  p('fixture.dart:543:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:549:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int gctrl_1__closure(int a, int b, int e, int c) {
  p('fixture.dart:555:5 gctrl_1__closure');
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
  p('fixture.dart:570:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:573:17 func-lit');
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
  p('fixture.dart:586:5 gctrl_1__iface');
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
    p('fixture.dart:606:8 CtxImplC.run');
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
  p('fixture.dart:618:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int gctrl_1__field(int a, int b, int e, int c) {
  p('fixture.dart:625:5 gctrl_1__field');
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
  p('fixture.dart:644:6 ctrl_1__field');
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
  p('fixture.dart:659:5 gctrl_1__elem');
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
  p('fixture.dart:674:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try__call': flow_frr_try__call, 'flow_frr_try__generic': flow_frr_try__generic, 'flow_frr_try__file': flow_frr_try__file, 'flow_frr_try__pkg': flow_frr_try__pkg, 'flow_frr_try__closure': flow_frr_try__closure, 'flow_frr_try__iface': flow_frr_try__iface, 'flow_frr_try__field': flow_frr_try__field, 'flow_frr_try__elem': flow_frr_try__elem, 'flow_frr_cond__call': flow_frr_cond__call, 'flow_frr_cond__generic': flow_frr_cond__generic, 'flow_frr_cond__file': flow_frr_cond__file, 'flow_frr_cond__pkg': flow_frr_cond__pkg, 'flow_frr_cond__closure': flow_frr_cond__closure, 'flow_frr_cond__iface': flow_frr_cond__iface, 'flow_frr_cond__field': flow_frr_cond__field, 'flow_frr_cond__elem': flow_frr_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
