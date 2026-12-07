import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__call(int v, int w, int c) {
  p('fixture.dart:13:5 fflow_return_early__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__call(a, b, c);
  sink(r);
}

void flow_return_early__call() {
  p('fixture.dart:31:6 flow_return_early__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int fflow_return_early__generic(int v, int w, int c) {
  p('fixture.dart:37:5 fflow_return_early__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__generic() {
  p('fixture.dart:45:6 flow_return_early__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:51:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__generic(a, b, c);
  sink(r);
}

int fflow_return_early__file(int v, int w, int c) {
  p('fixture.dart:62:5 fflow_return_early__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__file() {
  p('fixture.dart:70:6 flow_return_early__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_return_early__pkg() {
  p('fixture.dart:76:6 flow_return_early__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int fflow_return_early__closure(int v, int w, int c) {
  p('fixture.dart:82:5 fflow_return_early__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__closure() {
  p('fixture.dart:90:6 flow_return_early__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:93:17 func-lit');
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
  p('fixture.dart:105:5 fflow_return_early__iface');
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
    p('fixture.dart:118:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__iface(a, b, c);
    sink(r);
  }
}

void flow_return_early__iface() {
  p('fixture.dart:129:6 flow_return_early__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int fflow_return_early__field(int v, int w, int c) {
  p('fixture.dart:136:5 fflow_return_early__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxE {
  int f = 0;
}

void flow_return_early__field() {
  p('fixture.dart:148:6 flow_return_early__field');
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
  p('fixture.dart:162:5 fflow_return_early__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__elem() {
  p('fixture.dart:170:6 flow_return_early__elem');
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
  p('fixture.dart:183:5 fflow_return_cond__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:191:6 ctxCallI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__call(a, b, c);
  sink(r);
}

void flow_return_cond__call() {
  p('fixture.dart:201:6 flow_return_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int fflow_return_cond__generic(int v, int w, int c) {
  p('fixture.dart:207:5 fflow_return_cond__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__generic() {
  p('fixture.dart:215:6 flow_return_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:221:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__generic(a, b, c);
  sink(r);
}

int fflow_return_cond__file(int v, int w, int c) {
  p('fixture.dart:232:5 fflow_return_cond__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__file() {
  p('fixture.dart:240:6 flow_return_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_return_cond__pkg() {
  p('fixture.dart:246:6 flow_return_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

int fflow_return_cond__closure(int v, int w, int c) {
  p('fixture.dart:252:5 fflow_return_cond__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__closure() {
  p('fixture.dart:260:6 flow_return_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:263:17 func-lit');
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
  p('fixture.dart:275:5 fflow_return_cond__iface');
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
    p('fixture.dart:288:8 CtxImplI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__iface(a, b, c);
    sink(r);
  }
}

void flow_return_cond__iface() {
  p('fixture.dart:299:6 flow_return_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int fflow_return_cond__field(int v, int w, int c) {
  p('fixture.dart:306:5 fflow_return_cond__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxI {
  int f = 0;
}

void flow_return_cond__field() {
  p('fixture.dart:318:6 flow_return_cond__field');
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
  p('fixture.dart:332:5 fflow_return_cond__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__elem() {
  p('fixture.dart:340:6 flow_return_cond__elem');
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
  p('fixture.dart:353:5 fctrl_1__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:361:6 ctxCallC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__call(a, b, c);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:371:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int fctrl_1__generic(int v, int w, int c) {
  p('fixture.dart:377:5 fctrl_1__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__generic() {
  p('fixture.dart:385:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:391:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__generic(a, b, c);
  sink(r);
}

int fctrl_1__file(int v, int w, int c) {
  p('fixture.dart:402:5 fctrl_1__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__file() {
  p('fixture.dart:410:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:416:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int fctrl_1__closure(int v, int w, int c) {
  p('fixture.dart:422:5 fctrl_1__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__closure() {
  p('fixture.dart:430:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:433:17 func-lit');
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
  p('fixture.dart:445:5 fctrl_1__iface');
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
    p('fixture.dart:458:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__iface(a, b, c);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:469:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int fctrl_1__field(int v, int w, int c) {
  p('fixture.dart:476:5 fctrl_1__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:488:6 ctrl_1__field');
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
  p('fixture.dart:502:5 fctrl_1__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__elem() {
  p('fixture.dart:510:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__call': flow_return_early__call, 'flow_return_early__generic': flow_return_early__generic, 'flow_return_early__file': flow_return_early__file, 'flow_return_early__pkg': flow_return_early__pkg, 'flow_return_early__closure': flow_return_early__closure, 'flow_return_early__iface': flow_return_early__iface, 'flow_return_early__field': flow_return_early__field, 'flow_return_early__elem': flow_return_early__elem, 'flow_return_cond__call': flow_return_cond__call, 'flow_return_cond__generic': flow_return_cond__generic, 'flow_return_cond__file': flow_return_cond__file, 'flow_return_cond__pkg': flow_return_cond__pkg, 'flow_return_cond__closure': flow_return_cond__closure, 'flow_return_cond__iface': flow_return_cond__iface, 'flow_return_cond__field': flow_return_cond__field, 'flow_return_cond__elem': flow_return_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
