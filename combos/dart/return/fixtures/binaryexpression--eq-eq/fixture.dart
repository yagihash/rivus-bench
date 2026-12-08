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

int ctxCallI(int ctxSrc) {
  p('fixture.dart:17:5 ctxCallI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__call(l0);
  final rr = kflow_left__call(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

void flow_left__call() {
  p('fixture.dart:28:6 flow_left__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

int kflow_left__generic(int v) {
  p('fixture.dart:35:5 kflow_left__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__generic() {
  p('fixture.dart:42:6 flow_left__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:49:5 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__generic(l0);
  final rr = kflow_left__generic(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

int kflow_left__closure(int v) {
  p('fixture.dart:61:5 kflow_left__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__closure() {
  p('fixture.dart:68:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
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
  p('fixture.dart:85:5 kflow_left__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:97:7 CtxImplI.run');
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
  p('fixture.dart:109:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int kflow_left__field(int v) {
  p('fixture.dart:117:5 kflow_left__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:127:8 CtxBoxI.run');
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
  p('fixture.dart:139:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int kflow_left__elem(int v) {
  p('fixture.dart:148:5 kflow_left__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:155:11 ctxElemI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__elem(l0);
  final rr = kflow_left__elem(r0);
  final r = l == rr;
  return <int>[r ? 1 : 0];
}

void flow_left__elem() {
  p('fixture.dart:166:6 flow_left__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int kctrl_1__call(int v) {
  p('fixture.dart:174:5 kctrl_1__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:181:5 ctxCallC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__call(l0);
  final rr = kctrl_1__call(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

void ctrl_1__call() {
  p('fixture.dart:192:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int kctrl_1__generic(int v) {
  p('fixture.dart:199:5 kctrl_1__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__generic() {
  p('fixture.dart:206:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:213:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__generic(l0);
  final rr = kctrl_1__generic(r0);
  final r = l == rr;
  return r ? 1 : 0;
}

int kctrl_1__closure(int v) {
  p('fixture.dart:225:5 kctrl_1__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__closure() {
  p('fixture.dart:232:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:235:17 func-lit');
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
  p('fixture.dart:249:5 kctrl_1__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:261:7 CtxImplC.run');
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
  p('fixture.dart:273:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int kctrl_1__field(int v) {
  p('fixture.dart:281:5 kctrl_1__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:291:8 CtxBoxC.run');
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
  p('fixture.dart:303:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int kctrl_1__elem(int v) {
  p('fixture.dart:312:5 kctrl_1__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:319:11 ctxElemC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__elem(l0);
  final rr = kctrl_1__elem(r0);
  final r = l == rr;
  return <int>[r ? 1 : 0];
}

void ctrl_1__elem() {
  p('fixture.dart:330:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
