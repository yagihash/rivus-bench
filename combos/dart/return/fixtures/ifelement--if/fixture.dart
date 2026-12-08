import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  return l.last;
}

void flow_ifel_then__call() {
  p('fixture.dart:18:6 flow_ifel_then__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_ifel_then__generic() {
  p('fixture.dart:25:6 flow_ifel_then__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:32:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  return l.last;
}

void flow_ifel_then__closure() {
  p('fixture.dart:41:6 flow_ifel_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:44:17 func-lit');
    final c = 30;
    final u = 40;
    final l = [10, if (c >= 0 && d()) ctxSrc];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:60:7 CtxImplE.run');
    final c = 30;
    final u = 40;
    final l = [10, if (c >= 0 && d()) ctxSrc];
    return l.last;
  }
}

void flow_ifel_then__iface() {
  p('fixture.dart:69:6 flow_ifel_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:80:8 CtxBoxE.run');
    final c = 30;
    final u = 40;
    final l = [10, if (c >= 0 && d()) ctxSrc];
    this.f = l.last;
  }
}

void flow_ifel_then__field() {
  p('fixture.dart:89:6 flow_ifel_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:98:11 ctxElemE');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  return <int>[l.last];
}

void flow_ifel_then__elem() {
  p('fixture.dart:106:6 flow_ifel_then__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:114:5 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  return l.last;
}

void flow_ifel_cond__call() {
  p('fixture.dart:122:6 flow_ifel_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_ifel_cond__generic() {
  p('fixture.dart:129:6 flow_ifel_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:136:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  return l.last;
}

void flow_ifel_cond__closure() {
  p('fixture.dart:145:6 flow_ifel_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:148:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    final l = [10, if (c >= 0 && d()) 20];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:164:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    final l = [10, if (c >= 0 && d()) 20];
    return l.last;
  }
}

void flow_ifel_cond__iface() {
  p('fixture.dart:173:6 flow_ifel_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:184:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 40;
    final l = [10, if (c >= 0 && d()) 20];
    this.f = l.last;
  }
}

void flow_ifel_cond__field() {
  p('fixture.dart:193:6 flow_ifel_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:202:11 ctxElemI');
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  return <int>[l.last];
}

void flow_ifel_cond__elem() {
  p('fixture.dart:210:6 flow_ifel_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:218:5 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  return l.last;
}

void ctrl_1__call() {
  p('fixture.dart:226:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:233:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:240:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  return l.last;
}

void ctrl_1__closure() {
  p('fixture.dart:249:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:252:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final l = [10, if (c >= 0 && d()) 20];
    return l.last;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:268:7 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    final l = [10, if (c >= 0 && d()) 20];
    return l.last;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:277:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:288:8 CtxBoxC.run');
    final c = 30;
    final u = ctxSrc;
    final l = [10, if (c >= 0 && d()) 20];
    this.f = l.last;
  }
}

void ctrl_1__field() {
  p('fixture.dart:297:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:306:11 ctxElemC');
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  return <int>[l.last];
}

void ctrl_1__elem() {
  p('fixture.dart:314:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ifel_then__call': flow_ifel_then__call, 'flow_ifel_then__generic': flow_ifel_then__generic, 'flow_ifel_then__closure': flow_ifel_then__closure, 'flow_ifel_then__iface': flow_ifel_then__iface, 'flow_ifel_then__field': flow_ifel_then__field, 'flow_ifel_then__elem': flow_ifel_then__elem, 'flow_ifel_cond__call': flow_ifel_cond__call, 'flow_ifel_cond__generic': flow_ifel_cond__generic, 'flow_ifel_cond__closure': flow_ifel_cond__closure, 'flow_ifel_cond__iface': flow_ifel_cond__iface, 'flow_ifel_cond__field': flow_ifel_cond__field, 'flow_ifel_cond__elem': flow_ifel_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
