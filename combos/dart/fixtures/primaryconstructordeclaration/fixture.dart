import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pdflow_primary_arg_field__call(final int x, var int y) {
  this {
    p('fixture.dart:14:3 Pdflow_primary_arg_field__call');
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:19:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__call(a, -5).x;
  sink(r);
}

void flow_primary_arg_field__call() {
  p('fixture.dart:27:6 flow_primary_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Pdflow_primary_arg_field__generic(final int x, var int y) {
  this {
    p('fixture.dart:34:3 Pdflow_primary_arg_field__generic');
  }
}

void flow_primary_arg_field__generic() {
  p('fixture.dart:39:6 flow_primary_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__generic(a, -5).x;
  sink(r);
}

class Pdflow_primary_arg_field__file(final int x, var int y) {
  this {
    p('fixture.dart:55:3 Pdflow_primary_arg_field__file');
  }
}

void flow_primary_arg_field__file() {
  p('fixture.dart:60:6 flow_primary_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_primary_arg_field__pkg() {
  p('fixture.dart:66:6 flow_primary_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Pdflow_primary_arg_field__closure(final int x, var int y) {
  this {
    p('fixture.dart:73:3 Pdflow_primary_arg_field__closure');
  }
}

void flow_primary_arg_field__closure() {
  p('fixture.dart:78:6 flow_primary_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:81:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__closure(a, -5).x;
    sink(r);
  };
  ctxCl();
}

class Pdflow_primary_arg_field__iface(final int x, var int y) {
  this {
    p('fixture.dart:92:3 Pdflow_primary_arg_field__iface');
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:102:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__iface(a, -5).x;
    sink(r);
  }
}

void flow_primary_arg_field__iface() {
  p('fixture.dart:111:6 flow_primary_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Pdflow_primary_arg_field__field(final int x, var int y) {
  this {
    p('fixture.dart:119:3 Pdflow_primary_arg_field__field');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_primary_arg_field__field() {
  p('fixture.dart:128:6 flow_primary_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__field(a, -5).x;
  sink(r);
}

class Pdflow_primary_arg_field__elem(final int x, var int y) {
  this {
    p('fixture.dart:141:3 Pdflow_primary_arg_field__elem');
  }
}

void flow_primary_arg_field__elem() {
  p('fixture.dart:146:6 flow_primary_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__elem(a, -5).x;
  sink(r);
}

class Pdctrl_1__call(final int x, var int y) {
  this {
    p('fixture.dart:158:3 Pdctrl_1__call');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:163:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__call(a, -5).x;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:171:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Pdctrl_1__generic(final int x, var int y) {
  this {
    p('fixture.dart:178:3 Pdctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:183:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:189:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__generic(a, -5).x;
  sink(r);
}

class Pdctrl_1__file(final int x, var int y) {
  this {
    p('fixture.dart:199:3 Pdctrl_1__file');
  }
}

void ctrl_1__file() {
  p('fixture.dart:204:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:210:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Pdctrl_1__closure(final int x, var int y) {
  this {
    p('fixture.dart:217:3 Pdctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:222:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:225:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__closure(a, -5).x;
    sink(r);
  };
  ctxCl();
}

class Pdctrl_1__iface(final int x, var int y) {
  this {
    p('fixture.dart:236:3 Pdctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:246:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__iface(a, -5).x;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:255:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Pdctrl_1__field(final int x, var int y) {
  this {
    p('fixture.dart:263:3 Pdctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:272:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__field(a, -5).x;
  sink(r);
}

class Pdctrl_1__elem(final int x, var int y) {
  this {
    p('fixture.dart:285:3 Pdctrl_1__elem');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:290:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__elem(a, -5).x;
  sink(r);
}

class Pdflow_primary_arg_field_string__call(final String x, var String y) {
  this {
    p('fixture.dart:302:3 Pdflow_primary_arg_field_string__call');
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:307:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__call(a, "mark").x;
  sinkString(r);
}

void flow_primary_arg_field_string__call() {
  p('fixture.dart:315:6 flow_primary_arg_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Pdflow_primary_arg_field_string__generic(final String x, var String y) {
  this {
    p('fixture.dart:322:3 Pdflow_primary_arg_field_string__generic');
  }
}

void flow_primary_arg_field_string__generic() {
  p('fixture.dart:327:6 flow_primary_arg_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:333:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__generic(a, "mark").x;
  sinkString(r);
}

class Pdflow_primary_arg_field_string__file(final String x, var String y) {
  this {
    p('fixture.dart:343:3 Pdflow_primary_arg_field_string__file');
  }
}

void flow_primary_arg_field_string__file() {
  p('fixture.dart:348:6 flow_primary_arg_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_primary_arg_field_string__pkg() {
  p('fixture.dart:354:6 flow_primary_arg_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Pdflow_primary_arg_field_string__closure(final String x, var String y) {
  this {
    p('fixture.dart:361:3 Pdflow_primary_arg_field_string__closure');
  }
}

void flow_primary_arg_field_string__closure() {
  p('fixture.dart:366:6 flow_primary_arg_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:369:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Pdflow_primary_arg_field_string__closure(a, "mark").x;
    sinkString(r);
  };
  ctxCl();
}

class Pdflow_primary_arg_field_string__iface(final String x, var String y) {
  this {
    p('fixture.dart:380:3 Pdflow_primary_arg_field_string__iface');
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:390:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Pdflow_primary_arg_field_string__iface(a, "mark").x;
    sinkString(r);
  }
}

void flow_primary_arg_field_string__iface() {
  p('fixture.dart:399:6 flow_primary_arg_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Pdflow_primary_arg_field_string__field(final String x, var String y) {
  this {
    p('fixture.dart:407:3 Pdflow_primary_arg_field_string__field');
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_primary_arg_field_string__field() {
  p('fixture.dart:416:6 flow_primary_arg_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__field(a, "mark").x;
  sinkString(r);
}

class Pdflow_primary_arg_field_string__elem(final String x, var String y) {
  this {
    p('fixture.dart:429:3 Pdflow_primary_arg_field_string__elem');
  }
}

void flow_primary_arg_field_string__elem() {
  p('fixture.dart:434:6 flow_primary_arg_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__elem(a, "mark").x;
  sinkString(r);
}

class Pdctrl_2__call(final String x, var String y) {
  this {
    p('fixture.dart:446:3 Pdctrl_2__call');
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:451:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__call(a, "mark").x;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:459:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Pdctrl_2__generic(final String x, var String y) {
  this {
    p('fixture.dart:466:3 Pdctrl_2__generic');
  }
}

void ctrl_2__generic() {
  p('fixture.dart:471:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:477:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__generic(a, "mark").x;
  sinkString(r);
}

class Pdctrl_2__file(final String x, var String y) {
  this {
    p('fixture.dart:487:3 Pdctrl_2__file');
  }
}

void ctrl_2__file() {
  p('fixture.dart:492:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:498:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Pdctrl_2__closure(final String x, var String y) {
  this {
    p('fixture.dart:505:3 Pdctrl_2__closure');
  }
}

void ctrl_2__closure() {
  p('fixture.dart:510:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:513:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Pdctrl_2__closure(a, "mark").x;
    sinkString(r);
  };
  ctxCl();
}

class Pdctrl_2__iface(final String x, var String y) {
  this {
    p('fixture.dart:524:3 Pdctrl_2__iface');
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:534:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Pdctrl_2__iface(a, "mark").x;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:543:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Pdctrl_2__field(final String x, var String y) {
  this {
    p('fixture.dart:551:3 Pdctrl_2__field');
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:560:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__field(a, "mark").x;
  sinkString(r);
}

class Pdctrl_2__elem(final String x, var String y) {
  this {
    p('fixture.dart:573:3 Pdctrl_2__elem');
  }
}

void ctrl_2__elem() {
  p('fixture.dart:578:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__elem(a, "mark").x;
  sinkString(r);
}

class Pdflow_primary_arg_field__mixin(final int x, var int y) {
  this {
    p('fixture.dart:590:3 Pdflow_primary_arg_field__mixin');
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:596:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Pdflow_primary_arg_field__mixin(a, -5).x;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_primary_arg_field__mixin() {
  p('fixture.dart:607:6 flow_primary_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Pdctrl_1__mixin(final int x, var int y) {
  this {
    p('fixture.dart:615:3 Pdctrl_1__mixin');
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:621:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Pdctrl_1__mixin(a, -5).x;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:632:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Pdflow_primary_arg_field_string__mixin(final String x, var String y) {
  this {
    p('fixture.dart:640:3 Pdflow_primary_arg_field_string__mixin');
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:646:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Pdflow_primary_arg_field_string__mixin(a, "mark").x;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_primary_arg_field_string__mixin() {
  p('fixture.dart:657:6 flow_primary_arg_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Pdctrl_2__mixin(final String x, var String y) {
  this {
    p('fixture.dart:665:3 Pdctrl_2__mixin');
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:671:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Pdctrl_2__mixin(a, "mark").x;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:682:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_primary_arg_field__call': flow_primary_arg_field__call, 'flow_primary_arg_field__generic': flow_primary_arg_field__generic, 'flow_primary_arg_field__file': flow_primary_arg_field__file, 'flow_primary_arg_field__pkg': flow_primary_arg_field__pkg, 'flow_primary_arg_field__closure': flow_primary_arg_field__closure, 'flow_primary_arg_field__iface': flow_primary_arg_field__iface, 'flow_primary_arg_field__field': flow_primary_arg_field__field, 'flow_primary_arg_field__elem': flow_primary_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_primary_arg_field_string__call': flow_primary_arg_field_string__call, 'flow_primary_arg_field_string__generic': flow_primary_arg_field_string__generic, 'flow_primary_arg_field_string__file': flow_primary_arg_field_string__file, 'flow_primary_arg_field_string__pkg': flow_primary_arg_field_string__pkg, 'flow_primary_arg_field_string__closure': flow_primary_arg_field_string__closure, 'flow_primary_arg_field_string__iface': flow_primary_arg_field_string__iface, 'flow_primary_arg_field_string__field': flow_primary_arg_field_string__field, 'flow_primary_arg_field_string__elem': flow_primary_arg_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_primary_arg_field__mixin': flow_primary_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_primary_arg_field_string__mixin': flow_primary_arg_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
