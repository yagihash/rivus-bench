import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__call(int v, int w, int c) {
  p('fixture.dart:10:5 fflow_return_early__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__call(a, b, c);
  sink(r);
}

void flow_return_early__call() {
  p('fixture.dart:28:6 flow_return_early__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int fflow_return_early__generic(int v, int w, int c) {
  p('fixture.dart:34:5 fflow_return_early__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__generic() {
  p('fixture.dart:42:6 flow_return_early__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__generic(a, b, c);
  sink(r);
}

int fflow_return_early__closure(int v, int w, int c) {
  p('fixture.dart:59:5 fflow_return_early__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__closure() {
  p('fixture.dart:67:6 flow_return_early__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:70:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__closure(a, b, c);
    sink(r);
  };
  ctxCl();
}

int fflow_return_early__iface(int v, int w, int c) {
  p('fixture.dart:82:5 fflow_return_early__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:95:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__iface(a, b, c);
    sink(r);
  }
}

void flow_return_early__iface() {
  p('fixture.dart:106:6 flow_return_early__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int fflow_return_early__field(int v, int w, int c) {
  p('fixture.dart:113:5 fflow_return_early__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxE {
  int f = 0;
}

void flow_return_early__field() {
  p('fixture.dart:125:6 flow_return_early__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__field(a, b, c);
  sink(r);
}

int fflow_return_early__elem(int v, int w, int c) {
  p('fixture.dart:139:5 fflow_return_early__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__elem() {
  p('fixture.dart:147:6 flow_return_early__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__elem(a, b, c);
  sink(r);
}

int fflow_return_cond__call(int v, int w, int c) {
  p('fixture.dart:160:5 fflow_return_cond__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:168:6 ctxCallI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__call(a, b, c);
  sink(r);
}

void flow_return_cond__call() {
  p('fixture.dart:178:6 flow_return_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int fflow_return_cond__generic(int v, int w, int c) {
  p('fixture.dart:184:5 fflow_return_cond__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__generic() {
  p('fixture.dart:192:6 flow_return_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:198:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__generic(a, b, c);
  sink(r);
}

int fflow_return_cond__closure(int v, int w, int c) {
  p('fixture.dart:209:5 fflow_return_cond__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__closure() {
  p('fixture.dart:217:6 flow_return_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:220:17 func-lit');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__closure(a, b, c);
    sink(r);
  };
  ctxCl();
}

int fflow_return_cond__iface(int v, int w, int c) {
  p('fixture.dart:232:5 fflow_return_cond__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:245:8 CtxImplI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__iface(a, b, c);
    sink(r);
  }
}

void flow_return_cond__iface() {
  p('fixture.dart:256:6 flow_return_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int fflow_return_cond__field(int v, int w, int c) {
  p('fixture.dart:263:5 fflow_return_cond__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxI {
  int f = 0;
}

void flow_return_cond__field() {
  p('fixture.dart:275:6 flow_return_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__field(a, b, c);
  sink(r);
}

int fflow_return_cond__elem(int v, int w, int c) {
  p('fixture.dart:289:5 fflow_return_cond__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__elem() {
  p('fixture.dart:297:6 flow_return_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__elem(a, b, c);
  sink(r);
}

int fctrl_1__call(int v, int w, int c) {
  p('fixture.dart:310:5 fctrl_1__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:318:6 ctxCallC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__call(a, b, c);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:328:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int fctrl_1__generic(int v, int w, int c) {
  p('fixture.dart:334:5 fctrl_1__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__generic() {
  p('fixture.dart:342:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:348:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__generic(a, b, c);
  sink(r);
}

int fctrl_1__closure(int v, int w, int c) {
  p('fixture.dart:359:5 fctrl_1__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__closure() {
  p('fixture.dart:367:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:370:17 func-lit');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__closure(a, b, c);
    sink(r);
  };
  ctxCl();
}

int fctrl_1__iface(int v, int w, int c) {
  p('fixture.dart:382:5 fctrl_1__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:395:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__iface(a, b, c);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:406:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int fctrl_1__field(int v, int w, int c) {
  p('fixture.dart:413:5 fctrl_1__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:425:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__field(a, b, c);
  sink(r);
}

int fctrl_1__elem(int v, int w, int c) {
  p('fixture.dart:439:5 fctrl_1__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__elem() {
  p('fixture.dart:447:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__elem(a, b, c);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__call': flow_return_early__call, 'flow_return_early__generic': flow_return_early__generic, 'flow_return_early__closure': flow_return_early__closure, 'flow_return_early__iface': flow_return_early__iface, 'flow_return_early__field': flow_return_early__field, 'flow_return_early__elem': flow_return_early__elem, 'flow_return_cond__call': flow_return_cond__call, 'flow_return_cond__generic': flow_return_cond__generic, 'flow_return_cond__closure': flow_return_cond__closure, 'flow_return_cond__iface': flow_return_cond__iface, 'flow_return_cond__field': flow_return_cond__field, 'flow_return_cond__elem': flow_return_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
