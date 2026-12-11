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
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  sink(x);
}

void flow_left__call() {
  p('fixture.dart:22:6 flow_left__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_left__generic() {
  p('fixture.dart:28:6 flow_left__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:34:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  sink(x);
}

void flow_left__file() {
  p('fixture.dart:44:6 flow_left__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_left__pkg() {
  p('fixture.dart:50:6 flow_left__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_left__closure() {
  p('fixture.dart:56:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final c = 30;
    final u = 40;
    final int? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? 20;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:75:8 CtxImplE.run');
    final c = 30;
    final u = 40;
    final int? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? 20;
    sink(x);
  }
}

void flow_left__iface() {
  p('fixture.dart:85:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_left__field() {
  p('fixture.dart:96:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  sink(x);
}

void flow_left__elem() {
  p('fixture.dart:109:6 flow_left__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = 40;
  final int? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? 20;
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:121:6 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void flow_cond__call() {
  p('fixture.dart:130:6 flow_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_cond__generic() {
  p('fixture.dart:136:6 flow_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:142:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void flow_cond__file() {
  p('fixture.dart:152:6 flow_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_cond__pkg() {
  p('fixture.dart:158:6 flow_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_cond__closure() {
  p('fixture.dart:164:6 flow_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:167:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:183:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    sink(x);
  }
}

void flow_cond__iface() {
  p('fixture.dart:193:6 flow_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_cond__field() {
  p('fixture.dart:204:6 flow_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void flow_cond__elem() {
  p('fixture.dart:217:6 flow_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 40;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:229:6 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:238:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:244:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:250:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:260:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:266:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:272:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:275:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:291:8 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:301:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:312:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:325:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = ctxSrc;
  final int? a = c >= 0 && d() ? 10 : null;
  final x = a ?? 20;
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:337:6 ctxCallSE');
  final c = 30;
  final u = "c40";
  final String? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? "c20";
  sinkString(x);
}

void flow_left_string__call() {
  p('fixture.dart:346:6 flow_left_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_left_string__generic() {
  p('fixture.dart:352:6 flow_left_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:358:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final c = 30;
  final u = "c40";
  final String? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? "c20";
  sinkString(x);
}

void flow_left_string__file() {
  p('fixture.dart:368:6 flow_left_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_left_string__pkg() {
  p('fixture.dart:374:6 flow_left_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_left_string__closure() {
  p('fixture.dart:380:6 flow_left_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:383:17 func-lit');
    final c = 30;
    final u = "c40";
    final String? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? "c20";
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:399:8 CtxImplSE.run');
    final c = 30;
    final u = "c40";
    final String? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? "c20";
    sinkString(x);
  }
}

void flow_left_string__iface() {
  p('fixture.dart:409:6 flow_left_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_left_string__field() {
  p('fixture.dart:420:6 flow_left_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = "c40";
  final String? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? "c20";
  sinkString(x);
}

void flow_left_string__elem() {
  p('fixture.dart:433:6 flow_left_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = "c40";
  final String? a = c >= 0 && d() ? ctxSrc : null;
  final x = a ?? "c20";
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:445:6 ctxCallSC');
  final c = 30;
  final u = ctxSrc;
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? "c20";
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:454:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:460:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:466:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? "c20";
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:476:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:482:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:488:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:491:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final String? a = c >= 0 && d() ? "c10" : null;
    final x = a ?? "c20";
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:507:8 CtxImplSC.run');
    final c = 30;
    final u = ctxSrc;
    final String? a = c >= 0 && d() ? "c10" : null;
    final x = a ?? "c20";
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:517:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:528:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = ctxSrc;
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? "c20";
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:541:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = ctxSrc;
  final String? a = c >= 0 && d() ? "c10" : null;
  final x = a ?? "c20";
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:554:8 CtxMixinE.run');
    final c = 30;
    final u = 40;
    final int? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? 20;
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_left__mixin() {
  p('fixture.dart:566:6 flow_left__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:574:8 CtxMixinI.run');
    final c = ctxSrc;
    final u = 40;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_cond__mixin() {
  p('fixture.dart:586:6 flow_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:594:8 CtxMixinC.run');
    final c = 30;
    final u = ctxSrc;
    final int? a = c >= 0 && d() ? 10 : null;
    final x = a ?? 20;
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:606:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:614:8 CtxMixinSE.run');
    final c = 30;
    final u = "c40";
    final String? a = c >= 0 && d() ? ctxSrc : null;
    final x = a ?? "c20";
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_left_string__mixin() {
  p('fixture.dart:626:6 flow_left_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:634:8 CtxMixinSC.run');
    final c = 30;
    final u = ctxSrc;
    final String? a = c >= 0 && d() ? "c10" : null;
    final x = a ?? "c20";
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:646:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__file': flow_left__file, 'flow_left__pkg': flow_left__pkg, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'flow_cond__call': flow_cond__call, 'flow_cond__generic': flow_cond__generic, 'flow_cond__file': flow_cond__file, 'flow_cond__pkg': flow_cond__pkg, 'flow_cond__closure': flow_cond__closure, 'flow_cond__iface': flow_cond__iface, 'flow_cond__field': flow_cond__field, 'flow_cond__elem': flow_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_left_string__call': flow_left_string__call, 'flow_left_string__generic': flow_left_string__generic, 'flow_left_string__file': flow_left_string__file, 'flow_left_string__pkg': flow_left_string__pkg, 'flow_left_string__closure': flow_left_string__closure, 'flow_left_string__iface': flow_left_string__iface, 'flow_left_string__field': flow_left_string__field, 'flow_left_string__elem': flow_left_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_left__mixin': flow_left__mixin, 'flow_cond__mixin': flow_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_left_string__mixin': flow_left_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
