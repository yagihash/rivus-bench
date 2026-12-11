import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ptflow_generative_arg_field__call {
  final int w;

  Ptflow_generative_arg_field__call(int v) : w = v {
    p('fixture.dart:16:3 Ptflow_generative_arg_field__call');
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__call(a).w;
  sink(r);
}

void flow_generative_arg_field__call() {
  p('fixture.dart:29:6 flow_generative_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Ptflow_generative_arg_field__generic {
  final int w;

  Ptflow_generative_arg_field__generic(int v) : w = v {
    p('fixture.dart:38:3 Ptflow_generative_arg_field__generic');
  }
}

void flow_generative_arg_field__generic() {
  p('fixture.dart:43:6 flow_generative_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__generic(a).w;
  sink(r);
}

class Ptflow_generative_arg_field__file {
  final int w;

  Ptflow_generative_arg_field__file(int v) : w = v {
    p('fixture.dart:61:3 Ptflow_generative_arg_field__file');
  }
}

void flow_generative_arg_field__file() {
  p('fixture.dart:66:6 flow_generative_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_generative_arg_field__pkg() {
  p('fixture.dart:72:6 flow_generative_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Ptflow_generative_arg_field__closure {
  final int w;

  Ptflow_generative_arg_field__closure(int v) : w = v {
    p('fixture.dart:81:3 Ptflow_generative_arg_field__closure');
  }
}

void flow_generative_arg_field__closure() {
  p('fixture.dart:86:6 flow_generative_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:89:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__closure(a).w;
    sink(r);
  };
  ctxCl();
}

class Ptflow_generative_arg_field__iface {
  final int w;

  Ptflow_generative_arg_field__iface(int v) : w = v {
    p('fixture.dart:102:3 Ptflow_generative_arg_field__iface');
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
    final r = Ptflow_generative_arg_field__iface(a).w;
    sink(r);
  }
}

void flow_generative_arg_field__iface() {
  p('fixture.dart:121:6 flow_generative_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Ptflow_generative_arg_field__field {
  final int w;

  Ptflow_generative_arg_field__field(int v) : w = v {
    p('fixture.dart:131:3 Ptflow_generative_arg_field__field');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_generative_arg_field__field() {
  p('fixture.dart:140:6 flow_generative_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__field(a).w;
  sink(r);
}

class Ptflow_generative_arg_field__elem {
  final int w;

  Ptflow_generative_arg_field__elem(int v) : w = v {
    p('fixture.dart:155:3 Ptflow_generative_arg_field__elem');
  }
}

void flow_generative_arg_field__elem() {
  p('fixture.dart:160:6 flow_generative_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__elem(a).w;
  sink(r);
}

class Ptctrl_1__call {
  final int w;

  Ptctrl_1__call(int v) : w = v {
    p('fixture.dart:174:3 Ptctrl_1__call');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:179:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__call(a).w;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:187:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Ptctrl_1__generic {
  final int w;

  Ptctrl_1__generic(int v) : w = v {
    p('fixture.dart:196:3 Ptctrl_1__generic');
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
  final r = Ptctrl_1__generic(a).w;
  sink(r);
}

class Ptctrl_1__file {
  final int w;

  Ptctrl_1__file(int v) : w = v {
    p('fixture.dart:219:3 Ptctrl_1__file');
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

class Ptctrl_1__closure {
  final int w;

  Ptctrl_1__closure(int v) : w = v {
    p('fixture.dart:239:3 Ptctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:244:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:247:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__closure(a).w;
    sink(r);
  };
  ctxCl();
}

class Ptctrl_1__iface {
  final int w;

  Ptctrl_1__iface(int v) : w = v {
    p('fixture.dart:260:3 Ptctrl_1__iface');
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
    final r = Ptctrl_1__iface(a).w;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:279:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Ptctrl_1__field {
  final int w;

  Ptctrl_1__field(int v) : w = v {
    p('fixture.dart:289:3 Ptctrl_1__field');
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
  final r = Ptctrl_1__field(a).w;
  sink(r);
}

class Ptctrl_1__elem {
  final int w;

  Ptctrl_1__elem(int v) : w = v {
    p('fixture.dart:313:3 Ptctrl_1__elem');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:318:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__elem(a).w;
  sink(r);
}

class Ptflow_generative_arg_field_string__call {
  final String w;

  Ptflow_generative_arg_field_string__call(String v) : w = v {
    p('fixture.dart:332:3 Ptflow_generative_arg_field_string__call');
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:337:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ptflow_generative_arg_field_string__call(a).w;
  sinkString(r);
}

void flow_generative_arg_field_string__call() {
  p('fixture.dart:345:6 flow_generative_arg_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Ptflow_generative_arg_field_string__generic {
  final String w;

  Ptflow_generative_arg_field_string__generic(String v) : w = v {
    p('fixture.dart:354:3 Ptflow_generative_arg_field_string__generic');
  }
}

void flow_generative_arg_field_string__generic() {
  p('fixture.dart:359:6 flow_generative_arg_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:365:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Ptflow_generative_arg_field_string__generic(a).w;
  sinkString(r);
}

class Ptflow_generative_arg_field_string__file {
  final String w;

  Ptflow_generative_arg_field_string__file(String v) : w = v {
    p('fixture.dart:377:3 Ptflow_generative_arg_field_string__file');
  }
}

void flow_generative_arg_field_string__file() {
  p('fixture.dart:382:6 flow_generative_arg_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_generative_arg_field_string__pkg() {
  p('fixture.dart:388:6 flow_generative_arg_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Ptflow_generative_arg_field_string__closure {
  final String w;

  Ptflow_generative_arg_field_string__closure(String v) : w = v {
    p('fixture.dart:397:3 Ptflow_generative_arg_field_string__closure');
  }
}

void flow_generative_arg_field_string__closure() {
  p('fixture.dart:402:6 flow_generative_arg_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:405:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Ptflow_generative_arg_field_string__closure(a).w;
    sinkString(r);
  };
  ctxCl();
}

class Ptflow_generative_arg_field_string__iface {
  final String w;

  Ptflow_generative_arg_field_string__iface(String v) : w = v {
    p('fixture.dart:418:3 Ptflow_generative_arg_field_string__iface');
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
    final r = Ptflow_generative_arg_field_string__iface(a).w;
    sinkString(r);
  }
}

void flow_generative_arg_field_string__iface() {
  p('fixture.dart:437:6 flow_generative_arg_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Ptflow_generative_arg_field_string__field {
  final String w;

  Ptflow_generative_arg_field_string__field(String v) : w = v {
    p('fixture.dart:447:3 Ptflow_generative_arg_field_string__field');
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_generative_arg_field_string__field() {
  p('fixture.dart:456:6 flow_generative_arg_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Ptflow_generative_arg_field_string__field(a).w;
  sinkString(r);
}

class Ptflow_generative_arg_field_string__elem {
  final String w;

  Ptflow_generative_arg_field_string__elem(String v) : w = v {
    p('fixture.dart:471:3 Ptflow_generative_arg_field_string__elem');
  }
}

void flow_generative_arg_field_string__elem() {
  p('fixture.dart:476:6 flow_generative_arg_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Ptflow_generative_arg_field_string__elem(a).w;
  sinkString(r);
}

class Ptctrl_2__call {
  final String w;

  Ptctrl_2__call(String v) : w = v {
    p('fixture.dart:490:3 Ptctrl_2__call');
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:495:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ptctrl_2__call(a).w;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:503:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Ptctrl_2__generic {
  final String w;

  Ptctrl_2__generic(String v) : w = v {
    p('fixture.dart:512:3 Ptctrl_2__generic');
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
  final r = Ptctrl_2__generic(a).w;
  sinkString(r);
}

class Ptctrl_2__file {
  final String w;

  Ptctrl_2__file(String v) : w = v {
    p('fixture.dart:535:3 Ptctrl_2__file');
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

class Ptctrl_2__closure {
  final String w;

  Ptctrl_2__closure(String v) : w = v {
    p('fixture.dart:555:3 Ptctrl_2__closure');
  }
}

void ctrl_2__closure() {
  p('fixture.dart:560:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:563:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Ptctrl_2__closure(a).w;
    sinkString(r);
  };
  ctxCl();
}

class Ptctrl_2__iface {
  final String w;

  Ptctrl_2__iface(String v) : w = v {
    p('fixture.dart:576:3 Ptctrl_2__iface');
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
    final r = Ptctrl_2__iface(a).w;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:595:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Ptctrl_2__field {
  final String w;

  Ptctrl_2__field(String v) : w = v {
    p('fixture.dart:605:3 Ptctrl_2__field');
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
  final r = Ptctrl_2__field(a).w;
  sinkString(r);
}

class Ptctrl_2__elem {
  final String w;

  Ptctrl_2__elem(String v) : w = v {
    p('fixture.dart:629:3 Ptctrl_2__elem');
  }
}

void ctrl_2__elem() {
  p('fixture.dart:634:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Ptctrl_2__elem(a).w;
  sinkString(r);
}

class Ptflow_generative_arg_field__mixin {
  final int w;

  Ptflow_generative_arg_field__mixin(int v) : w = v {
    p('fixture.dart:648:3 Ptflow_generative_arg_field__mixin');
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:654:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__mixin(a).w;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_generative_arg_field__mixin() {
  p('fixture.dart:665:6 flow_generative_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Ptctrl_1__mixin {
  final int w;

  Ptctrl_1__mixin(int v) : w = v {
    p('fixture.dart:675:3 Ptctrl_1__mixin');
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:681:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__mixin(a).w;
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

class Ptflow_generative_arg_field_string__mixin {
  final String w;

  Ptflow_generative_arg_field_string__mixin(String v) : w = v {
    p('fixture.dart:702:3 Ptflow_generative_arg_field_string__mixin');
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:708:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Ptflow_generative_arg_field_string__mixin(a).w;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_generative_arg_field_string__mixin() {
  p('fixture.dart:719:6 flow_generative_arg_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Ptctrl_2__mixin {
  final String w;

  Ptctrl_2__mixin(String v) : w = v {
    p('fixture.dart:729:3 Ptctrl_2__mixin');
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:735:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Ptctrl_2__mixin(a).w;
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

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field__call': flow_generative_arg_field__call, 'flow_generative_arg_field__generic': flow_generative_arg_field__generic, 'flow_generative_arg_field__file': flow_generative_arg_field__file, 'flow_generative_arg_field__pkg': flow_generative_arg_field__pkg, 'flow_generative_arg_field__closure': flow_generative_arg_field__closure, 'flow_generative_arg_field__iface': flow_generative_arg_field__iface, 'flow_generative_arg_field__field': flow_generative_arg_field__field, 'flow_generative_arg_field__elem': flow_generative_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_generative_arg_field_string__call': flow_generative_arg_field_string__call, 'flow_generative_arg_field_string__generic': flow_generative_arg_field_string__generic, 'flow_generative_arg_field_string__file': flow_generative_arg_field_string__file, 'flow_generative_arg_field_string__pkg': flow_generative_arg_field_string__pkg, 'flow_generative_arg_field_string__closure': flow_generative_arg_field_string__closure, 'flow_generative_arg_field_string__iface': flow_generative_arg_field_string__iface, 'flow_generative_arg_field_string__field': flow_generative_arg_field_string__field, 'flow_generative_arg_field_string__elem': flow_generative_arg_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_generative_arg_field__mixin': flow_generative_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_generative_arg_field_string__mixin': flow_generative_arg_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
