import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallE');
  var x = ctxSrc, y = 20;
  sink(x);
}

void flow_declarator_initializer__call() {
  p('fixture.dart:19:6 flow_declarator_initializer__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_declarator_initializer__generic() {
  p('fixture.dart:25:6 flow_declarator_initializer__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:31:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = ctxSrc, y = 20;
  sink(x);
}

void flow_declarator_initializer__file() {
  p('fixture.dart:38:6 flow_declarator_initializer__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_declarator_initializer__pkg() {
  p('fixture.dart:44:6 flow_declarator_initializer__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_declarator_initializer__closure() {
  p('fixture.dart:50:6 flow_declarator_initializer__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:53:17 func-lit');
    var x = ctxSrc, y = 20;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:66:8 CtxImplE.run');
    var x = ctxSrc, y = 20;
    sink(x);
  }
}

void flow_declarator_initializer__iface() {
  p('fixture.dart:73:6 flow_declarator_initializer__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_declarator_initializer__field() {
  p('fixture.dart:84:6 flow_declarator_initializer__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = ctxSrc, y = 20;
  sink(x);
}

void flow_declarator_initializer__elem() {
  p('fixture.dart:94:6 flow_declarator_initializer__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = ctxSrc, y = 20;
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:103:6 ctxCallC');
  var x = 10, y = ctxSrc;
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:109:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:115:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:121:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10, y = ctxSrc;
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:128:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:134:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:140:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:143:17 func-lit');
    var x = 10, y = ctxSrc;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:156:8 CtxImplC.run');
    var x = 10, y = ctxSrc;
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:163:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:174:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10, y = ctxSrc;
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:184:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10, y = ctxSrc;
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declarator_initializer__call': flow_declarator_initializer__call, 'flow_declarator_initializer__generic': flow_declarator_initializer__generic, 'flow_declarator_initializer__file': flow_declarator_initializer__file, 'flow_declarator_initializer__pkg': flow_declarator_initializer__pkg, 'flow_declarator_initializer__closure': flow_declarator_initializer__closure, 'flow_declarator_initializer__iface': flow_declarator_initializer__iface, 'flow_declarator_initializer__field': flow_declarator_initializer__field, 'flow_declarator_initializer__elem': flow_declarator_initializer__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
