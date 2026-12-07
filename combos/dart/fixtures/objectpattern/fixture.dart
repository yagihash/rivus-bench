import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallI(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallI');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void flow_objpat_getter__call() {
  p('fixture.dart:19:6 flow_objpat_getter__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_objpat_getter__generic() {
  p('fixture.dart:25:6 flow_objpat_getter__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:31:6 ctxGenI');
  final int ctxSrc = ctxP;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void flow_objpat_getter__closure() {
  p('fixture.dart:41:6 flow_objpat_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:44:17 func-lit');
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      sink(v);
    }
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:60:8 CtxImplI.run');
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      sink(v);
    }
  }
}

void flow_objpat_getter__iface() {
  p('fixture.dart:70:6 flow_objpat_getter__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_objpat_getter__field() {
  p('fixture.dart:81:6 flow_objpat_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void flow_objpat_getter__elem() {
  p('fixture.dart:94:6 flow_objpat_getter__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:106:6 ctxCallC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctrl_1__call() {
  p('fixture.dart:115:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:121:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:127:6 ctxGenC');
  final int ctxSrc = ctxP;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctrl_1__closure() {
  p('fixture.dart:137:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:140:17 func-lit');
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sink(v);
    }
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:156:8 CtxImplC.run');
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
      sink(v);
    }
  }
}

void ctrl_1__iface() {
  p('fixture.dart:166:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:177:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctrl_1__elem() {
  p('fixture.dart:190:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_objpat_getter__call': flow_objpat_getter__call, 'flow_objpat_getter__generic': flow_objpat_getter__generic, 'flow_objpat_getter__closure': flow_objpat_getter__closure, 'flow_objpat_getter__iface': flow_objpat_getter__iface, 'flow_objpat_getter__field': flow_objpat_getter__field, 'flow_objpat_getter__elem': flow_objpat_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
