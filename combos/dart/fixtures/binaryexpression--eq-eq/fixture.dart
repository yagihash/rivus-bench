import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int kflow_left__call(int v) {
  p('fixture.dart:10:5 kflow_left__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:17:6 ctxCallI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__call(l0);
  final rr = kflow_left__call(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

void flow_left__call() {
  p('fixture.dart:28:6 flow_left__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int kflow_left__generic(int v) {
  p('fixture.dart:34:5 kflow_left__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__generic() {
  p('fixture.dart:41:6 flow_left__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:47:6 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__generic(l0);
  final rr = kflow_left__generic(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

int kflow_left__closure(int v) {
  p('fixture.dart:59:5 kflow_left__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__closure() {
  p('fixture.dart:66:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__closure(l0);
    final rr = kflow_left__closure(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

int kflow_left__iface(int v) {
  p('fixture.dart:82:5 kflow_left__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:94:8 CtxImplI.run');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__iface(l0);
    final rr = kflow_left__iface(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

void flow_left__iface() {
  p('fixture.dart:106:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int kflow_left__field(int v) {
  p('fixture.dart:113:5 kflow_left__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxI {
  int f = 0;
}

void flow_left__field() {
  p('fixture.dart:124:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__field(l0);
  final rr = kflow_left__field(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

int kflow_left__elem(int v) {
  p('fixture.dart:139:5 kflow_left__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__elem() {
  p('fixture.dart:146:6 flow_left__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__elem(l0);
  final rr = kflow_left__elem(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

int kctrl_1__call(int v) {
  p('fixture.dart:160:5 kctrl_1__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:167:6 ctxCallC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__call(l0);
  final rr = kctrl_1__call(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int kctrl_1__generic(int v) {
  p('fixture.dart:184:5 kctrl_1__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__generic() {
  p('fixture.dart:191:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:197:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__generic(l0);
  final rr = kctrl_1__generic(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

int kctrl_1__closure(int v) {
  p('fixture.dart:209:5 kctrl_1__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__closure() {
  p('fixture.dart:216:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:219:17 func-lit');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__closure(l0);
    final rr = kctrl_1__closure(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

int kctrl_1__iface(int v) {
  p('fixture.dart:232:5 kctrl_1__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:244:8 CtxImplC.run');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__iface(l0);
    final rr = kctrl_1__iface(r0);
    final r = l == rr;
    sink(r ? 1 : 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:256:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int kctrl_1__field(int v) {
  p('fixture.dart:263:5 kctrl_1__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:274:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__field(l0);
  final rr = kctrl_1__field(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

int kctrl_1__elem(int v) {
  p('fixture.dart:289:5 kctrl_1__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__elem() {
  p('fixture.dart:296:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__elem(l0);
  final rr = kctrl_1__elem(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
