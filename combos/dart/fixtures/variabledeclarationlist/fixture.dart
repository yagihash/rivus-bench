import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void flow_list_earlier_declarator__call() {
  p('fixture.dart:17:6 flow_list_earlier_declarator__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_list_earlier_declarator__generic() {
  p('fixture.dart:23:6 flow_list_earlier_declarator__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:29:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void flow_list_earlier_declarator__closure() {
  p('fixture.dart:37:6 flow_list_earlier_declarator__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:40:17 func-lit');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    sink(y);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:54:8 CtxImplE.run');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    sink(y);
  }
}

void flow_list_earlier_declarator__iface() {
  p('fixture.dart:62:6 flow_list_earlier_declarator__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_list_earlier_declarator__field() {
  p('fixture.dart:73:6 flow_list_earlier_declarator__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void flow_list_earlier_declarator__elem() {
  p('fixture.dart:84:6 flow_list_earlier_declarator__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:94:6 ctxCallC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctrl_1__call() {
  p('fixture.dart:101:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:107:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:113:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctrl_1__closure() {
  p('fixture.dart:121:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:124:17 func-lit');
    final u = ctxSrc;
    var x = 10, y = x + 20;
    sink(y);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:138:8 CtxImplC.run');
    final u = ctxSrc;
    var x = 10, y = x + 20;
    sink(y);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:146:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:157:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctrl_1__elem() {
  p('fixture.dart:168:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator__call': flow_list_earlier_declarator__call, 'flow_list_earlier_declarator__generic': flow_list_earlier_declarator__generic, 'flow_list_earlier_declarator__closure': flow_list_earlier_declarator__closure, 'flow_list_earlier_declarator__iface': flow_list_earlier_declarator__iface, 'flow_list_earlier_declarator__field': flow_list_earlier_declarator__field, 'flow_list_earlier_declarator__elem': flow_list_earlier_declarator__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
