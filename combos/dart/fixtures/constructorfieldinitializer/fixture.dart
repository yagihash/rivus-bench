import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fiflow_init_arg_field__call {
  final int b;
  Fiflow_init_arg_field__call(int v) : this.b = v;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__call(a).b;
  sink(r);
}

void flow_init_arg_field__call() {
  p('fixture.dart:26:6 flow_init_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fiflow_init_arg_field__generic {
  final int b;
  Fiflow_init_arg_field__generic(int v) : this.b = v;
}

void flow_init_arg_field__generic() {
  p('fixture.dart:37:6 flow_init_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__generic(a).b;
  sink(r);
}

class Fiflow_init_arg_field__file {
  final int b;
  Fiflow_init_arg_field__file(int v) : this.b = v;
}

void flow_init_arg_field__file() {
  p('fixture.dart:57:6 flow_init_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_init_arg_field__pkg() {
  p('fixture.dart:63:6 flow_init_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fiflow_init_arg_field__closure {
  final int b;
  Fiflow_init_arg_field__closure(int v) : this.b = v;
}

void flow_init_arg_field__closure() {
  p('fixture.dart:74:6 flow_init_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__closure(a).b;
    sink(r);
  };
  ctxCl();
}

class Fiflow_init_arg_field__iface {
  final int b;
  Fiflow_init_arg_field__iface(int v) : this.b = v;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:97:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__iface(a).b;
    sink(r);
  }
}

void flow_init_arg_field__iface() {
  p('fixture.dart:106:6 flow_init_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fiflow_init_arg_field__field {
  final int b;
  Fiflow_init_arg_field__field(int v) : this.b = v;
}

class CtxBoxE {
  int f = 0;
}

void flow_init_arg_field__field() {
  p('fixture.dart:122:6 flow_init_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__field(a).b;
  sink(r);
}

class Fiflow_init_arg_field__elem {
  final int b;
  Fiflow_init_arg_field__elem(int v) : this.b = v;
}

void flow_init_arg_field__elem() {
  p('fixture.dart:139:6 flow_init_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__elem(a).b;
  sink(r);
}

class Fictrl_1__call {
  final int b;
  Fictrl_1__call(int v) : this.b = v;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__call(a).b;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:163:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fictrl_1__generic {
  final int b;
  Fictrl_1__generic(int v) : this.b = v;
}

void ctrl_1__generic() {
  p('fixture.dart:174:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:180:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__generic(a).b;
  sink(r);
}

class Fictrl_1__file {
  final int b;
  Fictrl_1__file(int v) : this.b = v;
}

void ctrl_1__file() {
  p('fixture.dart:194:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:200:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fictrl_1__closure {
  final int b;
  Fictrl_1__closure(int v) : this.b = v;
}

void ctrl_1__closure() {
  p('fixture.dart:211:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:214:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__closure(a).b;
    sink(r);
  };
  ctxCl();
}

class Fictrl_1__iface {
  final int b;
  Fictrl_1__iface(int v) : this.b = v;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__iface(a).b;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fictrl_1__field {
  final int b;
  Fictrl_1__field(int v) : this.b = v;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__field(a).b;
  sink(r);
}

class Fictrl_1__elem {
  final int b;
  Fictrl_1__elem(int v) : this.b = v;
}

void ctrl_1__elem() {
  p('fixture.dart:276:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__elem(a).b;
  sink(r);
}

class Fiflow_init_arg_field_string__call {
  final String b;
  Fiflow_init_arg_field_string__call(String v) : this.b = v;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:292:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Fiflow_init_arg_field_string__call(a).b;
  sinkString(r);
}

void flow_init_arg_field_string__call() {
  p('fixture.dart:300:6 flow_init_arg_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fiflow_init_arg_field_string__generic {
  final String b;
  Fiflow_init_arg_field_string__generic(String v) : this.b = v;
}

void flow_init_arg_field_string__generic() {
  p('fixture.dart:311:6 flow_init_arg_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:317:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Fiflow_init_arg_field_string__generic(a).b;
  sinkString(r);
}

class Fiflow_init_arg_field_string__file {
  final String b;
  Fiflow_init_arg_field_string__file(String v) : this.b = v;
}

void flow_init_arg_field_string__file() {
  p('fixture.dart:331:6 flow_init_arg_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_init_arg_field_string__pkg() {
  p('fixture.dart:337:6 flow_init_arg_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fiflow_init_arg_field_string__closure {
  final String b;
  Fiflow_init_arg_field_string__closure(String v) : this.b = v;
}

void flow_init_arg_field_string__closure() {
  p('fixture.dart:348:6 flow_init_arg_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:351:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Fiflow_init_arg_field_string__closure(a).b;
    sinkString(r);
  };
  ctxCl();
}

class Fiflow_init_arg_field_string__iface {
  final String b;
  Fiflow_init_arg_field_string__iface(String v) : this.b = v;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:371:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Fiflow_init_arg_field_string__iface(a).b;
    sinkString(r);
  }
}

void flow_init_arg_field_string__iface() {
  p('fixture.dart:380:6 flow_init_arg_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fiflow_init_arg_field_string__field {
  final String b;
  Fiflow_init_arg_field_string__field(String v) : this.b = v;
}

class CtxBoxSE {
  String f = "";
}

void flow_init_arg_field_string__field() {
  p('fixture.dart:396:6 flow_init_arg_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Fiflow_init_arg_field_string__field(a).b;
  sinkString(r);
}

class Fiflow_init_arg_field_string__elem {
  final String b;
  Fiflow_init_arg_field_string__elem(String v) : this.b = v;
}

void flow_init_arg_field_string__elem() {
  p('fixture.dart:413:6 flow_init_arg_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Fiflow_init_arg_field_string__elem(a).b;
  sinkString(r);
}

class Fictrl_2__call {
  final String b;
  Fictrl_2__call(String v) : this.b = v;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:429:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Fictrl_2__call(a).b;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:437:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fictrl_2__generic {
  final String b;
  Fictrl_2__generic(String v) : this.b = v;
}

void ctrl_2__generic() {
  p('fixture.dart:448:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:454:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = Fictrl_2__generic(a).b;
  sinkString(r);
}

class Fictrl_2__file {
  final String b;
  Fictrl_2__file(String v) : this.b = v;
}

void ctrl_2__file() {
  p('fixture.dart:468:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:474:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fictrl_2__closure {
  final String b;
  Fictrl_2__closure(String v) : this.b = v;
}

void ctrl_2__closure() {
  p('fixture.dart:485:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:488:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Fictrl_2__closure(a).b;
    sinkString(r);
  };
  ctxCl();
}

class Fictrl_2__iface {
  final String b;
  Fictrl_2__iface(String v) : this.b = v;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:508:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Fictrl_2__iface(a).b;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:517:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Fictrl_2__field {
  final String b;
  Fictrl_2__field(String v) : this.b = v;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:533:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = Fictrl_2__field(a).b;
  sinkString(r);
}

class Fictrl_2__elem {
  final String b;
  Fictrl_2__elem(String v) : this.b = v;
}

void ctrl_2__elem() {
  p('fixture.dart:550:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Fictrl_2__elem(a).b;
  sinkString(r);
}

class Fiflow_init_arg_field__mixin {
  final int b;
  Fiflow_init_arg_field__mixin(int v) : this.b = v;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:567:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__mixin(a).b;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_init_arg_field__mixin() {
  p('fixture.dart:578:6 flow_init_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Fictrl_1__mixin {
  final int b;
  Fictrl_1__mixin(int v) : this.b = v;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:591:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__mixin(a).b;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:602:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fiflow_init_arg_field_string__mixin {
  final String b;
  Fiflow_init_arg_field_string__mixin(String v) : this.b = v;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:615:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Fiflow_init_arg_field_string__mixin(a).b;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_init_arg_field_string__mixin() {
  p('fixture.dart:626:6 flow_init_arg_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Fictrl_2__mixin {
  final String b;
  Fictrl_2__mixin(String v) : this.b = v;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:639:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Fictrl_2__mixin(a).b;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:650:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field__call': flow_init_arg_field__call, 'flow_init_arg_field__generic': flow_init_arg_field__generic, 'flow_init_arg_field__file': flow_init_arg_field__file, 'flow_init_arg_field__pkg': flow_init_arg_field__pkg, 'flow_init_arg_field__closure': flow_init_arg_field__closure, 'flow_init_arg_field__iface': flow_init_arg_field__iface, 'flow_init_arg_field__field': flow_init_arg_field__field, 'flow_init_arg_field__elem': flow_init_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_init_arg_field_string__call': flow_init_arg_field_string__call, 'flow_init_arg_field_string__generic': flow_init_arg_field_string__generic, 'flow_init_arg_field_string__file': flow_init_arg_field_string__file, 'flow_init_arg_field_string__pkg': flow_init_arg_field_string__pkg, 'flow_init_arg_field_string__closure': flow_init_arg_field_string__closure, 'flow_init_arg_field_string__iface': flow_init_arg_field_string__iface, 'flow_init_arg_field_string__field': flow_init_arg_field_string__field, 'flow_init_arg_field_string__elem': flow_init_arg_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_init_arg_field__mixin': flow_init_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_init_arg_field_string__mixin': flow_init_arg_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
