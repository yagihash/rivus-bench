import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int kflow_left__call(int v) {
  p('fixture.dart:13:5 kflow_left__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:20:6 ctxCallI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__call(l0);
  final rr = kflow_left__call(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

void flow_left__call() {
  p('fixture.dart:31:6 flow_left__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int kflow_left__generic(int v) {
  p('fixture.dart:37:5 kflow_left__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__generic() {
  p('fixture.dart:44:6 flow_left__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:50:6 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__generic(l0);
  final rr = kflow_left__generic(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kflow_left__file(int v) {
  p('fixture.dart:62:5 kflow_left__file');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__file() {
  p('fixture.dart:69:6 flow_left__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_left__pkg() {
  p('fixture.dart:75:6 flow_left__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

int kflow_left__closure(int v) {
  p('fixture.dart:81:5 kflow_left__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__closure() {
  p('fixture.dart:88:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:91:17 func-lit');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__closure(l0);
    final rr = kflow_left__closure(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

int kflow_left__iface(int v) {
  p('fixture.dart:104:5 kflow_left__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:116:8 CtxImplI.run');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__iface(l0);
    final rr = kflow_left__iface(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

void flow_left__iface() {
  p('fixture.dart:128:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int kflow_left__field(int v) {
  p('fixture.dart:135:5 kflow_left__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxI {
  int f = 0;
}

void flow_left__field() {
  p('fixture.dart:146:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__field(l0);
  final rr = kflow_left__field(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kflow_left__elem(int v) {
  p('fixture.dart:161:5 kflow_left__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__elem() {
  p('fixture.dart:168:6 flow_left__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__elem(l0);
  final rr = kflow_left__elem(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kctrl_1__call(int v) {
  p('fixture.dart:182:5 kctrl_1__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:189:6 ctxCallC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__call(l0);
  final rr = kctrl_1__call(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

void ctrl_1__call() {
  p('fixture.dart:200:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int kctrl_1__generic(int v) {
  p('fixture.dart:206:5 kctrl_1__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__generic() {
  p('fixture.dart:213:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:219:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__generic(l0);
  final rr = kctrl_1__generic(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kctrl_1__file(int v) {
  p('fixture.dart:231:5 kctrl_1__file');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__file() {
  p('fixture.dart:238:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:244:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int kctrl_1__closure(int v) {
  p('fixture.dart:250:5 kctrl_1__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__closure() {
  p('fixture.dart:257:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:260:17 func-lit');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__closure(l0);
    final rr = kctrl_1__closure(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

int kctrl_1__iface(int v) {
  p('fixture.dart:273:5 kctrl_1__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:285:8 CtxImplC.run');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__iface(l0);
    final rr = kctrl_1__iface(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:297:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int kctrl_1__field(int v) {
  p('fixture.dart:304:5 kctrl_1__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:315:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__field(l0);
  final rr = kctrl_1__field(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kctrl_1__elem(int v) {
  p('fixture.dart:330:5 kctrl_1__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__elem() {
  p('fixture.dart:337:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__elem(l0);
  final rr = kctrl_1__elem(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__file': flow_left__file, 'flow_left__pkg': flow_left__pkg, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
