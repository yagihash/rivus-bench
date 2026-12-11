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
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  sink(x);
}

void flow_eq_right__call() {
  p('fixture.dart:23:6 flow_eq_right__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_eq_right__generic() {
  p('fixture.dart:29:6 flow_eq_right__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  sink(x);
}

void flow_eq_right__file() {
  p('fixture.dart:46:6 flow_eq_right__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_eq_right__pkg() {
  p('fixture.dart:52:6 flow_eq_right__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_eq_right__closure() {
  p('fixture.dart:58:6 flow_eq_right__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:78:8 CtxImplE.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    sink(x);
  }
}

void flow_eq_right__iface() {
  p('fixture.dart:89:6 flow_eq_right__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_eq_right__field() {
  p('fixture.dart:100:6 flow_eq_right__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  sink(x);
}

void flow_eq_right__elem() {
  p('fixture.dart:114:6 flow_eq_right__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:127:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:137:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:143:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:149:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:160:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:166:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:172:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:175:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:192:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:203:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:214:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:228:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:241:6 ctxCallSE');
  final u = "c30";
  final a = "c10";
  final b = ctxSrc;
  var x = a;
  x = b;
  sinkString(x);
}

void flow_eq_right_string__call() {
  p('fixture.dart:251:6 flow_eq_right_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_eq_right_string__generic() {
  p('fixture.dart:257:6 flow_eq_right_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:263:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  final a = "c10";
  final b = ctxSrc;
  var x = a;
  x = b;
  sinkString(x);
}

void flow_eq_right_string__file() {
  p('fixture.dart:274:6 flow_eq_right_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_eq_right_string__pkg() {
  p('fixture.dart:280:6 flow_eq_right_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_eq_right_string__closure() {
  p('fixture.dart:286:6 flow_eq_right_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:289:17 func-lit');
    final u = "c30";
    final a = "c10";
    final b = ctxSrc;
    var x = a;
    x = b;
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:306:8 CtxImplSE.run');
    final u = "c30";
    final a = "c10";
    final b = ctxSrc;
    var x = a;
    x = b;
    sinkString(x);
  }
}

void flow_eq_right_string__iface() {
  p('fixture.dart:317:6 flow_eq_right_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_eq_right_string__field() {
  p('fixture.dart:328:6 flow_eq_right_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  final a = "c10";
  final b = ctxSrc;
  var x = a;
  x = b;
  sinkString(x);
}

void flow_eq_right_string__elem() {
  p('fixture.dart:342:6 flow_eq_right_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  final a = "c10";
  final b = ctxSrc;
  var x = a;
  x = b;
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:355:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  var x = a;
  x = b;
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:365:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:371:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:377:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  var x = a;
  x = b;
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:388:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:394:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:400:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:403:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    var x = a;
    x = b;
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:420:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    var x = a;
    x = b;
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:431:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:442:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  var x = a;
  x = b;
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:456:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  var x = a;
  x = b;
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:470:8 CtxMixinE.run');
    final u = 30;
    final a = 10;
    final b = ctxSrc;
    var x = a;
    x = b;
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_eq_right__mixin() {
  p('fixture.dart:483:6 flow_eq_right__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:491:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    var x = a;
    x = b;
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:504:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:512:8 CtxMixinSE.run');
    final u = "c30";
    final a = "c10";
    final b = ctxSrc;
    var x = a;
    x = b;
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_eq_right_string__mixin() {
  p('fixture.dart:525:6 flow_eq_right_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:533:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    var x = a;
    x = b;
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:546:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_eq_right__call': flow_eq_right__call, 'flow_eq_right__generic': flow_eq_right__generic, 'flow_eq_right__file': flow_eq_right__file, 'flow_eq_right__pkg': flow_eq_right__pkg, 'flow_eq_right__closure': flow_eq_right__closure, 'flow_eq_right__iface': flow_eq_right__iface, 'flow_eq_right__field': flow_eq_right__field, 'flow_eq_right__elem': flow_eq_right__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_eq_right_string__call': flow_eq_right_string__call, 'flow_eq_right_string__generic': flow_eq_right_string__generic, 'flow_eq_right_string__file': flow_eq_right_string__file, 'flow_eq_right_string__pkg': flow_eq_right_string__pkg, 'flow_eq_right_string__closure': flow_eq_right_string__closure, 'flow_eq_right_string__iface': flow_eq_right_string__iface, 'flow_eq_right_string__field': flow_eq_right_string__field, 'flow_eq_right_string__elem': flow_eq_right_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_eq_right__mixin': flow_eq_right__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_eq_right_string__mixin': flow_eq_right_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
