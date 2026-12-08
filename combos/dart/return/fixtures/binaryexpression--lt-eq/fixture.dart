import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallI(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallI');
  final u = 30;
  final r = ctxSrc <= 20;
  return r ? 1 : 0;
}

void flow_left__call() {
  p('fixture.dart:17:6 flow_left__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_left__generic() {
  p('fixture.dart:24:6 flow_left__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:31:5 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final r = ctxSrc <= 20;
  return r ? 1 : 0;
}

void flow_left__closure() {
  p('fixture.dart:39:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:42:17 func-lit');
    final u = 30;
    final r = ctxSrc <= 20;
    return r ? 1 : 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:57:7 CtxImplI.run');
    final u = 30;
    final r = ctxSrc <= 20;
    return r ? 1 : 0;
  }
}

void flow_left__iface() {
  p('fixture.dart:65:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:76:8 CtxBoxI.run');
    final u = 30;
    final r = ctxSrc <= 20;
    this.f = r ? 1 : 0;
  }
}

void flow_left__field() {
  p('fixture.dart:84:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:93:11 ctxElemI');
  final u = 30;
  final r = ctxSrc <= 20;
  return <int>[r ? 1 : 0];
}

void flow_left__elem() {
  p('fixture.dart:100:6 flow_left__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:108:5 ctxCallC');
  final u = ctxSrc;
  final r = 10 <= 20;
  return r ? 1 : 0;
}

void ctrl_1__call() {
  p('fixture.dart:115:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:122:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:129:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final r = 10 <= 20;
  return r ? 1 : 0;
}

void ctrl_1__closure() {
  p('fixture.dart:137:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:140:17 func-lit');
    final u = ctxSrc;
    final r = 10 <= 20;
    return r ? 1 : 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:155:7 CtxImplC.run');
    final u = ctxSrc;
    final r = 10 <= 20;
    return r ? 1 : 0;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:163:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:174:8 CtxBoxC.run');
    final u = ctxSrc;
    final r = 10 <= 20;
    this.f = r ? 1 : 0;
  }
}

void ctrl_1__field() {
  p('fixture.dart:182:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:191:11 ctxElemC');
  final u = ctxSrc;
  final r = 10 <= 20;
  return <int>[r ? 1 : 0];
}

void ctrl_1__elem() {
  p('fixture.dart:198:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
