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
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_bind__call() {
  p('fixture.dart:23:6 flow_case_bind__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_case_bind__generic() {
  p('fixture.dart:29:6 flow_case_bind__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_bind__file() {
  p('fixture.dart:46:6 flow_case_bind__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_case_bind__pkg() {
  p('fixture.dart:52:6 flow_case_bind__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_case_bind__closure() {
  p('fixture.dart:58:6 flow_case_bind__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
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
    p('fixture.dart:78:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

void flow_case_bind__iface() {
  p('fixture.dart:89:6 flow_case_bind__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_case_bind__field() {
  p('fixture.dart:100:6 flow_case_bind__field');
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
  p('fixture.dart:114:6 flow_case_bind__elem');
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
  p('fixture.dart:127:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_test__call() {
  p('fixture.dart:137:6 flow_case_test__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_case_test__generic() {
  p('fixture.dart:143:6 flow_case_test__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:149:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void flow_case_test__file() {
  p('fixture.dart:160:6 flow_case_test__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_case_test__pkg() {
  p('fixture.dart:166:6 flow_case_test__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_case_test__closure() {
  p('fixture.dart:172:6 flow_case_test__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:175:17 func-lit');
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
    p('fixture.dart:192:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

void flow_case_test__iface() {
  p('fixture.dart:203:6 flow_case_test__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_case_test__field() {
  p('fixture.dart:214:6 flow_case_test__field');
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
  p('fixture.dart:228:6 flow_case_test__elem');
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
  p('fixture.dart:241:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctrl_1__call() {
  p('fixture.dart:251:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:257:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:263:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctrl_1__file() {
  p('fixture.dart:274:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:280:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:286:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:289:17 func-lit');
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
    p('fixture.dart:306:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:317:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:328:6 ctrl_1__field');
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
  p('fixture.dart:342:6 ctrl_1__elem');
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

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:355:6 ctxCallSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void flow_case_bind_string__call() {
  p('fixture.dart:365:6 flow_case_bind_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_case_bind_string__generic() {
  p('fixture.dart:371:6 flow_case_bind_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:377:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void flow_case_bind_string__file() {
  p('fixture.dart:388:6 flow_case_bind_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_case_bind_string__pkg() {
  p('fixture.dart:394:6 flow_case_bind_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_case_bind_string__closure() {
  p('fixture.dart:400:6 flow_case_bind_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:403:17 func-lit');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = ["", if (o case String v when v != "") v];
    sinkString(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:420:8 CtxImplSE.run');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = ["", if (o case String v when v != "") v];
    sinkString(l.last);
  }
}

void flow_case_bind_string__iface() {
  p('fixture.dart:431:6 flow_case_bind_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_case_bind_string__field() {
  p('fixture.dart:442:6 flow_case_bind_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void flow_case_bind_string__elem() {
  p('fixture.dart:456:6 flow_case_bind_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:469:6 ctxCallSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void ctrl_2__call() {
  p('fixture.dart:479:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:485:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:491:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void ctrl_2__file() {
  p('fixture.dart:502:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:508:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:514:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:517:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = ["", if (o case String v when v != "") v];
    sinkString(l.last);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:534:8 CtxImplSC.run');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = ["", if (o case String v when v != "") v];
    sinkString(l.last);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:545:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:556:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void ctrl_2__elem() {
  p('fixture.dart:570:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:584:8 CtxMixinE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

class CtxHostE with CtxMixinE {}

void flow_case_bind__mixin() {
  p('fixture.dart:597:6 flow_case_bind__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:605:8 CtxMixinI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

class CtxHostI with CtxMixinI {}

void flow_case_test__mixin() {
  p('fixture.dart:618:6 flow_case_test__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:626:8 CtxMixinC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = [0, if (o case int v when v != 0) v];
    sink(l.last);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:639:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:647:8 CtxMixinSE.run');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = ["", if (o case String v when v != "") v];
    sinkString(l.last);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_case_bind_string__mixin() {
  p('fixture.dart:660:6 flow_case_bind_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:668:8 CtxMixinSC.run');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final Object o = c >= 0 && d() ? a : 1.5;
    final l = ["", if (o case String v when v != "") v];
    sinkString(l.last);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:681:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_case_bind__call': flow_case_bind__call, 'flow_case_bind__generic': flow_case_bind__generic, 'flow_case_bind__file': flow_case_bind__file, 'flow_case_bind__pkg': flow_case_bind__pkg, 'flow_case_bind__closure': flow_case_bind__closure, 'flow_case_bind__iface': flow_case_bind__iface, 'flow_case_bind__field': flow_case_bind__field, 'flow_case_bind__elem': flow_case_bind__elem, 'flow_case_test__call': flow_case_test__call, 'flow_case_test__generic': flow_case_test__generic, 'flow_case_test__file': flow_case_test__file, 'flow_case_test__pkg': flow_case_test__pkg, 'flow_case_test__closure': flow_case_test__closure, 'flow_case_test__iface': flow_case_test__iface, 'flow_case_test__field': flow_case_test__field, 'flow_case_test__elem': flow_case_test__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_case_bind_string__call': flow_case_bind_string__call, 'flow_case_bind_string__generic': flow_case_bind_string__generic, 'flow_case_bind_string__file': flow_case_bind_string__file, 'flow_case_bind_string__pkg': flow_case_bind_string__pkg, 'flow_case_bind_string__closure': flow_case_bind_string__closure, 'flow_case_bind_string__iface': flow_case_bind_string__iface, 'flow_case_bind_string__field': flow_case_bind_string__field, 'flow_case_bind_string__elem': flow_case_bind_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_case_bind__mixin': flow_case_bind__mixin, 'flow_case_test__mixin': flow_case_test__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_case_bind_string__mixin': flow_case_bind_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
