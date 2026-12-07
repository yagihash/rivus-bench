import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  sink(l.last);
}

void flow_ifel_then__call() {
  p('fixture.dart:18:6 flow_ifel_then__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_ifel_then__generic() {
  p('fixture.dart:24:6 flow_ifel_then__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:30:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  sink(l.last);
}

void flow_ifel_then__closure() {
  p('fixture.dart:39:6 flow_ifel_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:42:17 func-lit');
    final c = 30;
    final u = 40;
    final l = [10, if (c >= 0 && d()) ctxSrc];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:57:8 CtxImplE.run');
    final c = 30;
    final u = 40;
    final l = [10, if (c >= 0 && d()) ctxSrc];
    sink(l.last);
  }
}

void flow_ifel_then__iface() {
  p('fixture.dart:66:6 flow_ifel_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_ifel_then__field() {
  p('fixture.dart:77:6 flow_ifel_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  sink(l.last);
}

void flow_ifel_then__elem() {
  p('fixture.dart:89:6 flow_ifel_then__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  sink(l.last);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:100:6 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void flow_ifel_cond__call() {
  p('fixture.dart:108:6 flow_ifel_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_ifel_cond__generic() {
  p('fixture.dart:114:6 flow_ifel_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:120:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void flow_ifel_cond__closure() {
  p('fixture.dart:129:6 flow_ifel_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:132:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    final l = [10, if (c >= 0 && d()) 20];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:147:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    final l = [10, if (c >= 0 && d()) 20];
    sink(l.last);
  }
}

void flow_ifel_cond__iface() {
  p('fixture.dart:156:6 flow_ifel_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_ifel_cond__field() {
  p('fixture.dart:167:6 flow_ifel_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void flow_ifel_cond__elem() {
  p('fixture.dart:179:6 flow_ifel_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:190:6 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctrl_1__call() {
  p('fixture.dart:198:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:204:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:210:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctrl_1__closure() {
  p('fixture.dart:219:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:222:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final l = [10, if (c >= 0 && d()) 20];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:237:8 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    final l = [10, if (c >= 0 && d()) 20];
    sink(l.last);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:246:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:257:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctrl_1__elem() {
  p('fixture.dart:269:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ifel_then__call': flow_ifel_then__call, 'flow_ifel_then__generic': flow_ifel_then__generic, 'flow_ifel_then__closure': flow_ifel_then__closure, 'flow_ifel_then__iface': flow_ifel_then__iface, 'flow_ifel_then__field': flow_ifel_then__field, 'flow_ifel_then__elem': flow_ifel_then__elem, 'flow_ifel_cond__call': flow_ifel_cond__call, 'flow_ifel_cond__generic': flow_ifel_cond__generic, 'flow_ifel_cond__closure': flow_ifel_cond__closure, 'flow_ifel_cond__iface': flow_ifel_cond__iface, 'flow_ifel_cond__field': flow_ifel_cond__field, 'flow_ifel_cond__elem': flow_ifel_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
