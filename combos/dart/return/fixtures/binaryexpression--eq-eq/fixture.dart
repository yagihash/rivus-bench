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

int ctxCallI(int ctxSrc) {
  p('fixture.dart:20:5 ctxCallI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__call(l0);
  final rr = kflow_left__call(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

void flow_left__call() {
  p('fixture.dart:31:6 flow_left__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

int kflow_left__generic(int v) {
  p('fixture.dart:38:5 kflow_left__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__generic() {
  p('fixture.dart:45:6 flow_left__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:52:5 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__generic(l0);
  final rr = kflow_left__generic(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

int kflow_left__file(int v) {
  p('fixture.dart:64:5 kflow_left__file');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__file() {
  p('fixture.dart:71:6 flow_left__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_left__pkg() {
  p('fixture.dart:78:6 flow_left__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

int kflow_left__closure(int v) {
  p('fixture.dart:85:5 kflow_left__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__closure() {
  p('fixture.dart:92:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:95:17 func-lit');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__closure(l0);
    final rr = kflow_left__closure(r0);
    final r = l == rr;
    return r ? 1 : 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int kflow_left__iface(int v) {
  p('fixture.dart:109:5 kflow_left__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:121:7 CtxImplI.run');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__iface(l0);
    final rr = kflow_left__iface(r0);
    final r = l == rr;
    return r ? 1 : 0;
  }
}

void flow_left__iface() {
  p('fixture.dart:133:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int kflow_left__field(int v) {
  p('fixture.dart:141:5 kflow_left__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:151:8 CtxBoxI.run');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__field(l0);
    final rr = kflow_left__field(r0);
    final r = l == rr;
    this.f = r ? 1 : 0;
  }
}

void flow_left__field() {
  p('fixture.dart:163:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int kflow_left__elem(int v) {
  p('fixture.dart:172:5 kflow_left__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:179:11 ctxElemI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__elem(l0);
  final rr = kflow_left__elem(r0);
  final r = l == rr;
  return <int>[r ? 1 : 0];
}

void flow_left__elem() {
  p('fixture.dart:190:6 flow_left__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int kctrl_1__call(int v) {
  p('fixture.dart:198:5 kctrl_1__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:205:5 ctxCallC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__call(l0);
  final rr = kctrl_1__call(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

void ctrl_1__call() {
  p('fixture.dart:216:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int kctrl_1__generic(int v) {
  p('fixture.dart:223:5 kctrl_1__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__generic() {
  p('fixture.dart:230:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:237:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__generic(l0);
  final rr = kctrl_1__generic(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

int kctrl_1__file(int v) {
  p('fixture.dart:249:5 kctrl_1__file');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__file() {
  p('fixture.dart:256:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:263:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

int kctrl_1__closure(int v) {
  p('fixture.dart:270:5 kctrl_1__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__closure() {
  p('fixture.dart:277:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:280:17 func-lit');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__closure(l0);
    final rr = kctrl_1__closure(r0);
    final r = l == rr;
    return r ? 1 : 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int kctrl_1__iface(int v) {
  p('fixture.dart:294:5 kctrl_1__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:306:7 CtxImplC.run');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__iface(l0);
    final rr = kctrl_1__iface(r0);
    final r = l == rr;
    return r ? 1 : 0;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:318:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int kctrl_1__field(int v) {
  p('fixture.dart:326:5 kctrl_1__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:336:8 CtxBoxC.run');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__field(l0);
    final rr = kctrl_1__field(r0);
    final r = l == rr;
    this.f = r ? 1 : 0;
  }
}

void ctrl_1__field() {
  p('fixture.dart:348:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int kctrl_1__elem(int v) {
  p('fixture.dart:357:5 kctrl_1__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:364:11 ctxElemC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__elem(l0);
  final rr = kctrl_1__elem(r0);
  final r = l == rr;
  return <int>[r ? 1 : 0];
}

void ctrl_1__elem() {
  p('fixture.dart:375:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int kflow_left__mixin(int v) {
  p('fixture.dart:383:5 kflow_left__mixin');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:391:7 CtxMixinI.run');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__mixin(l0);
    final rr = kflow_left__mixin(r0);
    final r = l == rr;
    return r ? 1 : 0;
  }
}

class CtxHostI with CtxMixinI {}

void flow_left__mixin() {
  p('fixture.dart:405:6 flow_left__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int kctrl_1__mixin(int v) {
  p('fixture.dart:413:5 kctrl_1__mixin');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:421:7 CtxMixinC.run');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__mixin(l0);
    final rr = kctrl_1__mixin(r0);
    final r = l == rr;
    return r ? 1 : 0;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:435:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__file': flow_left__file, 'flow_left__pkg': flow_left__pkg, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_left__mixin': flow_left__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
