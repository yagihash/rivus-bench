import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rnflow_named_primary_field__call.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:16:3 Rnflow_named_primary_field__call.make');
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__call.make(a).x;
  sink(r);
}

void flow_named_primary_field__call() {
  p('fixture.dart:29:6 flow_named_primary_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Rnflow_named_primary_field__generic.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:38:3 Rnflow_named_primary_field__generic.make');
  }
}

void flow_named_primary_field__generic() {
  p('fixture.dart:43:6 flow_named_primary_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__generic.make(a).x;
  sink(r);
}

class Rnflow_named_primary_field__file.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:61:3 Rnflow_named_primary_field__file.make');
  }
}

void flow_named_primary_field__file() {
  p('fixture.dart:66:6 flow_named_primary_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_named_primary_field__pkg() {
  p('fixture.dart:72:6 flow_named_primary_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Rnflow_named_primary_field__closure.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:81:3 Rnflow_named_primary_field__closure.make');
  }
}

void flow_named_primary_field__closure() {
  p('fixture.dart:86:6 flow_named_primary_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:89:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__closure.make(a).x;
    sink(r);
  };
  ctxCl();
}

class Rnflow_named_primary_field__iface.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:102:3 Rnflow_named_primary_field__iface.make');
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
    final r = Rnflow_named_primary_field__iface.make(a).x;
    sink(r);
  }
}

void flow_named_primary_field__iface() {
  p('fixture.dart:121:6 flow_named_primary_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Rnflow_named_primary_field__field.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:131:3 Rnflow_named_primary_field__field.make');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_named_primary_field__field() {
  p('fixture.dart:140:6 flow_named_primary_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__field.make(a).x;
  sink(r);
}

class Rnflow_named_primary_field__elem.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:155:3 Rnflow_named_primary_field__elem.make');
  }
}

void flow_named_primary_field__elem() {
  p('fixture.dart:160:6 flow_named_primary_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__elem.make(a).x;
  sink(r);
}

class Rnctrl_1__call.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:174:3 Rnctrl_1__call.make');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:179:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__call.make(a).x;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:187:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Rnctrl_1__generic.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:196:3 Rnctrl_1__generic.make');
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
  final r = Rnctrl_1__generic.make(a).x;
  sink(r);
}

class Rnctrl_1__file.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:219:3 Rnctrl_1__file.make');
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

class Rnctrl_1__closure.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:239:3 Rnctrl_1__closure.make');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:244:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:247:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__closure.make(a).x;
    sink(r);
  };
  ctxCl();
}

class Rnctrl_1__iface.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:260:3 Rnctrl_1__iface.make');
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
    final r = Rnctrl_1__iface.make(a).x;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:279:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Rnctrl_1__field.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:289:3 Rnctrl_1__field.make');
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
  final r = Rnctrl_1__field.make(a).x;
  sink(r);
}

class Rnctrl_1__elem.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:313:3 Rnctrl_1__elem.make');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:318:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__elem.make(a).x;
  sink(r);
}

class Rnflow_named_primary_field_string__call.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:332:3 Rnflow_named_primary_field_string__call.make');
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:337:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__call.make(a).x;
  sinkString(r);
}

void flow_named_primary_field_string__call() {
  p('fixture.dart:345:6 flow_named_primary_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Rnflow_named_primary_field_string__generic.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:354:3 Rnflow_named_primary_field_string__generic.make');
  }
}

void flow_named_primary_field_string__generic() {
  p('fixture.dart:359:6 flow_named_primary_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:365:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__generic.make(a).x;
  sinkString(r);
}

class Rnflow_named_primary_field_string__file.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:377:3 Rnflow_named_primary_field_string__file.make');
  }
}

void flow_named_primary_field_string__file() {
  p('fixture.dart:382:6 flow_named_primary_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_named_primary_field_string__pkg() {
  p('fixture.dart:388:6 flow_named_primary_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Rnflow_named_primary_field_string__closure.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:397:3 Rnflow_named_primary_field_string__closure.make');
  }
}

void flow_named_primary_field_string__closure() {
  p('fixture.dart:402:6 flow_named_primary_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:405:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Rnflow_named_primary_field_string__closure.make(a).x;
    sinkString(r);
  };
  ctxCl();
}

class Rnflow_named_primary_field_string__iface.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:418:3 Rnflow_named_primary_field_string__iface.make');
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
    final r = Rnflow_named_primary_field_string__iface.make(a).x;
    sinkString(r);
  }
}

void flow_named_primary_field_string__iface() {
  p('fixture.dart:437:6 flow_named_primary_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Rnflow_named_primary_field_string__field.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:447:3 Rnflow_named_primary_field_string__field.make');
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_named_primary_field_string__field() {
  p('fixture.dart:456:6 flow_named_primary_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__field.make(a).x;
  sinkString(r);
}

class Rnflow_named_primary_field_string__elem.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:471:3 Rnflow_named_primary_field_string__elem.make');
  }
}

void flow_named_primary_field_string__elem() {
  p('fixture.dart:476:6 flow_named_primary_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Rnflow_named_primary_field_string__elem.make(a).x;
  sinkString(r);
}

class Rnctrl_2__call.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:490:3 Rnctrl_2__call.make');
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:495:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__call.make(a).x;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:503:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Rnctrl_2__generic.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:512:3 Rnctrl_2__generic.make');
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
  final r = Rnctrl_2__generic.make(a).x;
  sinkString(r);
}

class Rnctrl_2__file.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:535:3 Rnctrl_2__file.make');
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

class Rnctrl_2__closure.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:555:3 Rnctrl_2__closure.make');
  }
}

void ctrl_2__closure() {
  p('fixture.dart:560:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:563:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Rnctrl_2__closure.make(a).x;
    sinkString(r);
  };
  ctxCl();
}

class Rnctrl_2__iface.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:576:3 Rnctrl_2__iface.make');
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
    final r = Rnctrl_2__iface.make(a).x;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:595:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Rnctrl_2__field.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:605:3 Rnctrl_2__field.make');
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
  final r = Rnctrl_2__field.make(a).x;
  sinkString(r);
}

class Rnctrl_2__elem.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:629:3 Rnctrl_2__elem.make');
  }
}

void ctrl_2__elem() {
  p('fixture.dart:634:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Rnctrl_2__elem.make(a).x;
  sinkString(r);
}

class Rnflow_named_primary_field__mixin.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:648:3 Rnflow_named_primary_field__mixin.make');
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:654:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__mixin.make(a).x;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_named_primary_field__mixin() {
  p('fixture.dart:665:6 flow_named_primary_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Rnctrl_1__mixin.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:675:3 Rnctrl_1__mixin.make');
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:681:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__mixin.make(a).x;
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

class Rnflow_named_primary_field_string__mixin.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:702:3 Rnflow_named_primary_field_string__mixin.make');
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:708:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Rnflow_named_primary_field_string__mixin.make(a).x;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_named_primary_field_string__mixin() {
  p('fixture.dart:719:6 flow_named_primary_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Rnctrl_2__mixin.make(final String x) {
  final String y;

  this : y = x {
    p('fixture.dart:729:3 Rnctrl_2__mixin.make');
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:735:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Rnctrl_2__mixin.make(a).x;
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

final Map<String, dynamic Function()> flowVariants = {'flow_named_primary_field__call': flow_named_primary_field__call, 'flow_named_primary_field__generic': flow_named_primary_field__generic, 'flow_named_primary_field__file': flow_named_primary_field__file, 'flow_named_primary_field__pkg': flow_named_primary_field__pkg, 'flow_named_primary_field__closure': flow_named_primary_field__closure, 'flow_named_primary_field__iface': flow_named_primary_field__iface, 'flow_named_primary_field__field': flow_named_primary_field__field, 'flow_named_primary_field__elem': flow_named_primary_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_named_primary_field_string__call': flow_named_primary_field_string__call, 'flow_named_primary_field_string__generic': flow_named_primary_field_string__generic, 'flow_named_primary_field_string__file': flow_named_primary_field_string__file, 'flow_named_primary_field_string__pkg': flow_named_primary_field_string__pkg, 'flow_named_primary_field_string__closure': flow_named_primary_field_string__closure, 'flow_named_primary_field_string__iface': flow_named_primary_field_string__iface, 'flow_named_primary_field_string__field': flow_named_primary_field_string__field, 'flow_named_primary_field_string__elem': flow_named_primary_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_named_primary_field__mixin': flow_named_primary_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_named_primary_field_string__mixin': flow_named_primary_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
