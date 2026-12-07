import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_bind__call() {
  p('fixture.dart:20:6 flow_case_bind__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_case_bind__generic() {
  p('fixture.dart:26:6 flow_case_bind__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:32:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_bind__closure() {
  p('fixture.dart:43:6 flow_case_bind__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:46:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:63:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

void flow_case_bind__iface() {
  p('fixture.dart:74:6 flow_case_bind__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_case_bind__field() {
  p('fixture.dart:85:6 flow_case_bind__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_bind__elem() {
  p('fixture.dart:99:6 flow_case_bind__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:112:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_test__call() {
  p('fixture.dart:122:6 flow_case_test__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_case_test__generic() {
  p('fixture.dart:128:6 flow_case_test__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:134:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_test__closure() {
  p('fixture.dart:145:6 flow_case_test__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:148:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:165:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

void flow_case_test__iface() {
  p('fixture.dart:176:6 flow_case_test__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_case_test__field() {
  p('fixture.dart:187:6 flow_case_test__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_test__elem() {
  p('fixture.dart:201:6 flow_case_test__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:214:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctrl_1__call() {
  p('fixture.dart:224:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:230:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:236:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctrl_1__closure() {
  p('fixture.dart:247:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:250:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:267:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:278:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:289:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctrl_1__elem() {
  p('fixture.dart:303:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_case_bind__call': flow_case_bind__call, 'flow_case_bind__generic': flow_case_bind__generic, 'flow_case_bind__closure': flow_case_bind__closure, 'flow_case_bind__iface': flow_case_bind__iface, 'flow_case_bind__field': flow_case_bind__field, 'flow_case_bind__elem': flow_case_bind__elem, 'flow_case_test__call': flow_case_test__call, 'flow_case_test__generic': flow_case_test__generic, 'flow_case_test__closure': flow_case_test__closure, 'flow_case_test__iface': flow_case_test__iface, 'flow_case_test__field': flow_case_test__field, 'flow_case_test__elem': flow_case_test__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
