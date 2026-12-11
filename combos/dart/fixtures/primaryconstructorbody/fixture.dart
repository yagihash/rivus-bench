import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Qbflow_body_init_field__call(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:16:3 Qbflow_body_init_field__call');
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__call(a).y;
  sink(r);
}

void flow_body_init_field__call() {
  p('fixture.dart:29:6 flow_body_init_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Qbflow_body_init_field__generic(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:38:3 Qbflow_body_init_field__generic');
  }
}

void flow_body_init_field__generic() {
  p('fixture.dart:43:6 flow_body_init_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__generic(a).y;
  sink(r);
}

class Qbflow_body_init_field__file(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:61:3 Qbflow_body_init_field__file');
  }
}

void flow_body_init_field__file() {
  p('fixture.dart:66:6 flow_body_init_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_body_init_field__pkg() {
  p('fixture.dart:72:6 flow_body_init_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Qbflow_body_init_field__closure(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:81:3 Qbflow_body_init_field__closure');
  }
}

void flow_body_init_field__closure() {
  p('fixture.dart:86:6 flow_body_init_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:89:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Qbflow_body_init_field__closure(a).y;
    sink(r);
  };
  ctxCl();
}

class Qbflow_body_init_field__iface(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:102:3 Qbflow_body_init_field__iface');
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:112:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Qbflow_body_init_field__iface(a).y;
    sink(r);
  }
}

void flow_body_init_field__iface() {
  p('fixture.dart:121:6 flow_body_init_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Qbflow_body_init_field__field(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:131:3 Qbflow_body_init_field__field');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_body_init_field__field() {
  p('fixture.dart:140:6 flow_body_init_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__field(a).y;
  sink(r);
}

class Qbflow_body_init_field__elem(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:155:3 Qbflow_body_init_field__elem');
  }
}

void flow_body_init_field__elem() {
  p('fixture.dart:160:6 flow_body_init_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Qbflow_body_init_field__elem(a).y;
  sink(r);
}

class Qbctrl_1__call(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:174:3 Qbctrl_1__call');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:179:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__call(a).y;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:187:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Qbctrl_1__generic(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:196:3 Qbctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:201:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:207:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__generic(a).y;
  sink(r);
}

class Qbctrl_1__file(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:219:3 Qbctrl_1__file');
  }
}

void ctrl_1__file() {
  p('fixture.dart:224:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:230:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Qbctrl_1__closure(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:239:3 Qbctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:244:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:247:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Qbctrl_1__closure(a).y;
    sink(r);
  };
  ctxCl();
}

class Qbctrl_1__iface(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:260:3 Qbctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:270:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Qbctrl_1__iface(a).y;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:279:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Qbctrl_1__field(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:289:3 Qbctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:298:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__field(a).y;
  sink(r);
}

class Qbctrl_1__elem(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:313:3 Qbctrl_1__elem');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:318:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Qbctrl_1__elem(a).y;
  sink(r);
}

class Qbflow_body_init_field_string__call(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:332:3 Qbflow_body_init_field_string__call');
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:337:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__call(a).y;
  sinkString(r);
}

void flow_body_init_field_string__call() {
  p('fixture.dart:345:6 flow_body_init_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Qbflow_body_init_field_string__generic(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:354:3 Qbflow_body_init_field_string__generic');
  }
}

void flow_body_init_field_string__generic() {
  p('fixture.dart:359:6 flow_body_init_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:365:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__generic(a).y;
  sinkString(r);
}

class Qbflow_body_init_field_string__file(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:377:3 Qbflow_body_init_field_string__file');
  }
}

void flow_body_init_field_string__file() {
  p('fixture.dart:382:6 flow_body_init_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_body_init_field_string__pkg() {
  p('fixture.dart:388:6 flow_body_init_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Qbflow_body_init_field_string__closure(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:397:3 Qbflow_body_init_field_string__closure');
  }
}

void flow_body_init_field_string__closure() {
  p('fixture.dart:402:6 flow_body_init_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:405:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Qbflow_body_init_field_string__closure(a).y;
    sinkString(r);
  };
  ctxCl();
}

class Qbflow_body_init_field_string__iface(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:418:3 Qbflow_body_init_field_string__iface');
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:428:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Qbflow_body_init_field_string__iface(a).y;
    sinkString(r);
  }
}

void flow_body_init_field_string__iface() {
  p('fixture.dart:437:6 flow_body_init_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Qbflow_body_init_field_string__field(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:447:3 Qbflow_body_init_field_string__field');
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_body_init_field_string__field() {
  p('fixture.dart:456:6 flow_body_init_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__field(a).y;
  sinkString(r);
}

class Qbflow_body_init_field_string__elem(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:471:3 Qbflow_body_init_field_string__elem');
  }
}

void flow_body_init_field_string__elem() {
  p('fixture.dart:476:6 flow_body_init_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Qbflow_body_init_field_string__elem(a).y;
  sinkString(r);
}

class Qbctrl_2__call(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:490:3 Qbctrl_2__call');
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:495:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__call(a).y;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:503:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Qbctrl_2__generic(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:512:3 Qbctrl_2__generic');
  }
}

void ctrl_2__generic() {
  p('fixture.dart:517:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:523:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__generic(a).y;
  sinkString(r);
}

class Qbctrl_2__file(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:535:3 Qbctrl_2__file');
  }
}

void ctrl_2__file() {
  p('fixture.dart:540:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:546:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Qbctrl_2__closure(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:555:3 Qbctrl_2__closure');
  }
}

void ctrl_2__closure() {
  p('fixture.dart:560:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:563:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Qbctrl_2__closure(a).y;
    sinkString(r);
  };
  ctxCl();
}

class Qbctrl_2__iface(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:576:3 Qbctrl_2__iface');
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:586:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Qbctrl_2__iface(a).y;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:595:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Qbctrl_2__field(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:605:3 Qbctrl_2__field');
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:614:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__field(a).y;
  sinkString(r);
}

class Qbctrl_2__elem(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:629:3 Qbctrl_2__elem');
  }
}

void ctrl_2__elem() {
  p('fixture.dart:634:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Qbctrl_2__elem(a).y;
  sinkString(r);
}

class Qbflow_body_init_field__mixin(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:648:3 Qbflow_body_init_field__mixin');
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:654:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Qbflow_body_init_field__mixin(a).y;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_body_init_field__mixin() {
  p('fixture.dart:665:6 flow_body_init_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Qbctrl_1__mixin(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:675:3 Qbctrl_1__mixin');
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:681:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Qbctrl_1__mixin(a).y;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:692:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Qbflow_body_init_field_string__mixin(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:702:3 Qbflow_body_init_field_string__mixin');
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:708:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Qbflow_body_init_field_string__mixin(a).y;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_body_init_field_string__mixin() {
  p('fixture.dart:719:6 flow_body_init_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Qbctrl_2__mixin(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:729:3 Qbctrl_2__mixin');
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:735:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Qbctrl_2__mixin(a).y;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:746:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_init_field__call': flow_body_init_field__call, 'flow_body_init_field__generic': flow_body_init_field__generic, 'flow_body_init_field__file': flow_body_init_field__file, 'flow_body_init_field__pkg': flow_body_init_field__pkg, 'flow_body_init_field__closure': flow_body_init_field__closure, 'flow_body_init_field__iface': flow_body_init_field__iface, 'flow_body_init_field__field': flow_body_init_field__field, 'flow_body_init_field__elem': flow_body_init_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_body_init_field_string__call': flow_body_init_field_string__call, 'flow_body_init_field_string__generic': flow_body_init_field_string__generic, 'flow_body_init_field_string__file': flow_body_init_field_string__file, 'flow_body_init_field_string__pkg': flow_body_init_field_string__pkg, 'flow_body_init_field_string__closure': flow_body_init_field_string__closure, 'flow_body_init_field_string__iface': flow_body_init_field_string__iface, 'flow_body_init_field_string__field': flow_body_init_field_string__field, 'flow_body_init_field_string__elem': flow_body_init_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_body_init_field__mixin': flow_body_init_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_body_init_field_string__mixin': flow_body_init_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
