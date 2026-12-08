import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

void flow_list_earlier_declarator__call() {
  p('fixture.dart:17:6 flow_list_earlier_declarator__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_list_earlier_declarator__generic() {
  p('fixture.dart:24:6 flow_list_earlier_declarator__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:31:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

void flow_list_earlier_declarator__closure() {
  p('fixture.dart:39:6 flow_list_earlier_declarator__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:42:17 func-lit');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    return y;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:57:7 CtxImplE.run');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    return y;
  }
}

void flow_list_earlier_declarator__iface() {
  p('fixture.dart:65:6 flow_list_earlier_declarator__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:76:8 CtxBoxE.run');
    final u = 30;
    var x = ctxSrc, y = x + 20;
    this.f = y;
  }
}

void flow_list_earlier_declarator__field() {
  p('fixture.dart:84:6 flow_list_earlier_declarator__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:93:11 ctxElemE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return <int>[y];
}

void flow_list_earlier_declarator__elem() {
  p('fixture.dart:100:6 flow_list_earlier_declarator__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:108:5 ctxCallC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  return y;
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
  var x = 10, y = x + 20;
  return y;
}

void ctrl_1__closure() {
  p('fixture.dart:137:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:140:17 func-lit');
    final u = ctxSrc;
    var x = 10, y = x + 20;
    return y;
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
    var x = 10, y = x + 20;
    return y;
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
    var x = 10, y = x + 20;
    this.f = y;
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
  var x = 10, y = x + 20;
  return <int>[y];
}

void ctrl_1__elem() {
  p('fixture.dart:198:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator__call': flow_list_earlier_declarator__call, 'flow_list_earlier_declarator__generic': flow_list_earlier_declarator__generic, 'flow_list_earlier_declarator__closure': flow_list_earlier_declarator__closure, 'flow_list_earlier_declarator__iface': flow_list_earlier_declarator__iface, 'flow_list_earlier_declarator__field': flow_list_earlier_declarator__field, 'flow_list_earlier_declarator__elem': flow_list_earlier_declarator__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
