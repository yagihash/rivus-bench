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

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:193:6 ctxCallSE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

void flow_declarator_initializer_string__call() {
  p('fixture.dart:199:6 flow_declarator_initializer_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_declarator_initializer_string__generic() {
  p('fixture.dart:205:6 flow_declarator_initializer_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:211:6 ctxGenSE');
  final String ctxSrc = ctxP;
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

void flow_declarator_initializer_string__file() {
  p('fixture.dart:218:6 flow_declarator_initializer_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_declarator_initializer_string__pkg() {
  p('fixture.dart:224:6 flow_declarator_initializer_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_declarator_initializer_string__closure() {
  p('fixture.dart:230:6 flow_declarator_initializer_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:233:17 func-lit');
    var x = ctxSrc, y = "c20";
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:246:8 CtxImplSE.run');
    var x = ctxSrc, y = "c20";
    sinkString(x);
  }
}

void flow_declarator_initializer_string__iface() {
  p('fixture.dart:253:6 flow_declarator_initializer_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_declarator_initializer_string__field() {
  p('fixture.dart:264:6 flow_declarator_initializer_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

void flow_declarator_initializer_string__elem() {
  p('fixture.dart:274:6 flow_declarator_initializer_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:283:6 ctxCallSC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:289:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:295:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:301:6 ctxGenSC');
  final String ctxSrc = ctxP;
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:308:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:314:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:320:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:323:17 func-lit');
    var x = "c10", y = ctxSrc;
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:336:8 CtxImplSC.run');
    var x = "c10", y = ctxSrc;
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:343:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:354:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:364:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:374:8 CtxMixinE.run');
    var x = ctxSrc, y = 20;
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_declarator_initializer__mixin() {
  p('fixture.dart:383:6 flow_declarator_initializer__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:391:8 CtxMixinC.run');
    var x = 10, y = ctxSrc;
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:400:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:408:8 CtxMixinSE.run');
    var x = ctxSrc, y = "c20";
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_declarator_initializer_string__mixin() {
  p('fixture.dart:417:6 flow_declarator_initializer_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:425:8 CtxMixinSC.run');
    var x = "c10", y = ctxSrc;
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:434:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_declarator_initializer__call': flow_declarator_initializer__call, 'flow_declarator_initializer__generic': flow_declarator_initializer__generic, 'flow_declarator_initializer__file': flow_declarator_initializer__file, 'flow_declarator_initializer__pkg': flow_declarator_initializer__pkg, 'flow_declarator_initializer__closure': flow_declarator_initializer__closure, 'flow_declarator_initializer__iface': flow_declarator_initializer__iface, 'flow_declarator_initializer__field': flow_declarator_initializer__field, 'flow_declarator_initializer__elem': flow_declarator_initializer__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_declarator_initializer_string__call': flow_declarator_initializer_string__call, 'flow_declarator_initializer_string__generic': flow_declarator_initializer_string__generic, 'flow_declarator_initializer_string__file': flow_declarator_initializer_string__file, 'flow_declarator_initializer_string__pkg': flow_declarator_initializer_string__pkg, 'flow_declarator_initializer_string__closure': flow_declarator_initializer_string__closure, 'flow_declarator_initializer_string__iface': flow_declarator_initializer_string__iface, 'flow_declarator_initializer_string__field': flow_declarator_initializer_string__field, 'flow_declarator_initializer_string__elem': flow_declarator_initializer_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_declarator_initializer__mixin': flow_declarator_initializer__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_declarator_initializer_string__mixin': flow_declarator_initializer_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
