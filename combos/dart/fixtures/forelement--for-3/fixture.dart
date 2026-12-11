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
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void flow_for_3_body__call() {
  p('fixture.dart:22:6 flow_for_3_body__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_for_3_body__generic() {
  p('fixture.dart:28:6 flow_for_3_body__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void flow_for_3_body__file() {
  p('fixture.dart:44:6 flow_for_3_body__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_for_3_body__pkg() {
  p('fixture.dart:50:6 flow_for_3_body__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_for_3_body__closure() {
  p('fixture.dart:56:6 flow_for_3_body__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:75:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    sink(l.last);
  }
}

void flow_for_3_body__iface() {
  p('fixture.dart:85:6 flow_for_3_body__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_for_3_body__field() {
  p('fixture.dart:96:6 flow_for_3_body__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void flow_for_3_body__elem() {
  p('fixture.dart:109:6 flow_for_3_body__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:121:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void ctrl_1__call() {
  p('fixture.dart:130:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:136:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:142:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void ctrl_1__file() {
  p('fixture.dart:152:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:158:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:164:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:167:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    sink(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:183:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    sink(l.last);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:193:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:204:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void ctrl_1__elem() {
  p('fixture.dart:217:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [0, for (var i = 0; i < 1; i++) a + b];
  sink(l.last);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:229:6 ctxCallSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void flow_for_3_body_string__call() {
  p('fixture.dart:238:6 flow_for_3_body_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_for_3_body_string__generic() {
  p('fixture.dart:244:6 flow_for_3_body_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:250:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void flow_for_3_body_string__file() {
  p('fixture.dart:260:6 flow_for_3_body_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_for_3_body_string__pkg() {
  p('fixture.dart:266:6 flow_for_3_body_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_for_3_body_string__closure() {
  p('fixture.dart:272:6 flow_for_3_body_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:275:17 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = ["", for (var i = 0; i < 1; i++) a + b];
    sinkString(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:291:8 CtxImplSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = ["", for (var i = 0; i < 1; i++) a + b];
    sinkString(l.last);
  }
}

void flow_for_3_body_string__iface() {
  p('fixture.dart:301:6 flow_for_3_body_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_for_3_body_string__field() {
  p('fixture.dart:312:6 flow_for_3_body_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void flow_for_3_body_string__elem() {
  p('fixture.dart:325:6 flow_for_3_body_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:337:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void ctrl_2__call() {
  p('fixture.dart:346:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:352:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:358:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void ctrl_2__file() {
  p('fixture.dart:368:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:374:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:380:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:383:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = ["", for (var i = 0; i < 1; i++) a + b];
    sinkString(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:399:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = ["", for (var i = 0; i < 1; i++) a + b];
    sinkString(l.last);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:409:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:420:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

void ctrl_2__elem() {
  p('fixture.dart:433:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final l = ["", for (var i = 0; i < 1; i++) a + b];
  sinkString(l.last);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:446:8 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    sink(l.last);
  }
}

class CtxHostE with CtxMixinE {}

void flow_for_3_body__mixin() {
  p('fixture.dart:458:6 flow_for_3_body__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:466:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final l = [0, for (var i = 0; i < 1; i++) a + b];
    sink(l.last);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:478:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:486:8 CtxMixinSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final l = ["", for (var i = 0; i < 1; i++) a + b];
    sinkString(l.last);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_for_3_body_string__mixin() {
  p('fixture.dart:498:6 flow_for_3_body_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:506:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final l = ["", for (var i = 0; i < 1; i++) a + b];
    sinkString(l.last);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:518:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_for_3_body__call': flow_for_3_body__call, 'flow_for_3_body__generic': flow_for_3_body__generic, 'flow_for_3_body__file': flow_for_3_body__file, 'flow_for_3_body__pkg': flow_for_3_body__pkg, 'flow_for_3_body__closure': flow_for_3_body__closure, 'flow_for_3_body__iface': flow_for_3_body__iface, 'flow_for_3_body__field': flow_for_3_body__field, 'flow_for_3_body__elem': flow_for_3_body__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_for_3_body_string__call': flow_for_3_body_string__call, 'flow_for_3_body_string__generic': flow_for_3_body_string__generic, 'flow_for_3_body_string__file': flow_for_3_body_string__file, 'flow_for_3_body_string__pkg': flow_for_3_body_string__pkg, 'flow_for_3_body_string__closure': flow_for_3_body_string__closure, 'flow_for_3_body_string__iface': flow_for_3_body_string__iface, 'flow_for_3_body_string__field': flow_for_3_body_string__field, 'flow_for_3_body_string__elem': flow_for_3_body_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_for_3_body__mixin': flow_for_3_body__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_for_3_body_string__mixin': flow_for_3_body_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
