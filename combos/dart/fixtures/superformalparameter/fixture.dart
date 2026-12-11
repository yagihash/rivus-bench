import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Spflow_superformal_arg_field__call {
  final int a;

  Spflow_superformal_arg_field__call(this.a) {
    p('fixture.dart:16:3 Spflow_superformal_arg_field__call');
  }
}

class Sqflow_superformal_arg_field__call extends Spflow_superformal_arg_field__call {
  Sqflow_superformal_arg_field__call(super.a);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__call(a).a;
  sink(r);
}

void flow_superformal_arg_field__call() {
  p('fixture.dart:33:6 flow_superformal_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Spflow_superformal_arg_field__generic {
  final int a;

  Spflow_superformal_arg_field__generic(this.a) {
    p('fixture.dart:42:3 Spflow_superformal_arg_field__generic');
  }
}

class Sqflow_superformal_arg_field__generic extends Spflow_superformal_arg_field__generic {
  Sqflow_superformal_arg_field__generic(super.a);
}

void flow_superformal_arg_field__generic() {
  p('fixture.dart:51:6 flow_superformal_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:57:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__generic(a).a;
  sink(r);
}

class Spflow_superformal_arg_field__file {
  final int a;

  Spflow_superformal_arg_field__file(this.a) {
    p('fixture.dart:69:3 Spflow_superformal_arg_field__file');
  }
}

class Sqflow_superformal_arg_field__file extends Spflow_superformal_arg_field__file {
  Sqflow_superformal_arg_field__file(super.a);
}

void flow_superformal_arg_field__file() {
  p('fixture.dart:78:6 flow_superformal_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_superformal_arg_field__pkg() {
  p('fixture.dart:84:6 flow_superformal_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Spflow_superformal_arg_field__closure {
  final int a;

  Spflow_superformal_arg_field__closure(this.a) {
    p('fixture.dart:93:3 Spflow_superformal_arg_field__closure');
  }
}

class Sqflow_superformal_arg_field__closure extends Spflow_superformal_arg_field__closure {
  Sqflow_superformal_arg_field__closure(super.a);
}

void flow_superformal_arg_field__closure() {
  p('fixture.dart:102:6 flow_superformal_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:105:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Spflow_superformal_arg_field__iface {
  final int a;

  Spflow_superformal_arg_field__iface(this.a) {
    p('fixture.dart:118:3 Spflow_superformal_arg_field__iface');
  }
}

class Sqflow_superformal_arg_field__iface extends Spflow_superformal_arg_field__iface {
  Sqflow_superformal_arg_field__iface(super.a);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:132:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__iface(a).a;
    sink(r);
  }
}

void flow_superformal_arg_field__iface() {
  p('fixture.dart:141:6 flow_superformal_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Spflow_superformal_arg_field__field {
  final int a;

  Spflow_superformal_arg_field__field(this.a) {
    p('fixture.dart:151:3 Spflow_superformal_arg_field__field');
  }
}

class Sqflow_superformal_arg_field__field extends Spflow_superformal_arg_field__field {
  Sqflow_superformal_arg_field__field(super.a);
}

class CtxBoxE {
  int f = 0;
}

void flow_superformal_arg_field__field() {
  p('fixture.dart:164:6 flow_superformal_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__field(a).a;
  sink(r);
}

class Spflow_superformal_arg_field__elem {
  final int a;

  Spflow_superformal_arg_field__elem(this.a) {
    p('fixture.dart:179:3 Spflow_superformal_arg_field__elem');
  }
}

class Sqflow_superformal_arg_field__elem extends Spflow_superformal_arg_field__elem {
  Sqflow_superformal_arg_field__elem(super.a);
}

void flow_superformal_arg_field__elem() {
  p('fixture.dart:188:6 flow_superformal_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__elem(a).a;
  sink(r);
}

class Spctrl_1__call {
  final int a;

  Spctrl_1__call(this.a) {
    p('fixture.dart:202:3 Spctrl_1__call');
  }
}

class Sqctrl_1__call extends Spctrl_1__call {
  Sqctrl_1__call(super.a);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:211:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__call(a).a;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:219:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Spctrl_1__generic {
  final int a;

  Spctrl_1__generic(this.a) {
    p('fixture.dart:228:3 Spctrl_1__generic');
  }
}

class Sqctrl_1__generic extends Spctrl_1__generic {
  Sqctrl_1__generic(super.a);
}

void ctrl_1__generic() {
  p('fixture.dart:237:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:243:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__generic(a).a;
  sink(r);
}

class Spctrl_1__file {
  final int a;

  Spctrl_1__file(this.a) {
    p('fixture.dart:255:3 Spctrl_1__file');
  }
}

class Sqctrl_1__file extends Spctrl_1__file {
  Sqctrl_1__file(super.a);
}

void ctrl_1__file() {
  p('fixture.dart:264:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:270:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Spctrl_1__closure {
  final int a;

  Spctrl_1__closure(this.a) {
    p('fixture.dart:279:3 Spctrl_1__closure');
  }
}

class Sqctrl_1__closure extends Spctrl_1__closure {
  Sqctrl_1__closure(super.a);
}

void ctrl_1__closure() {
  p('fixture.dart:288:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:291:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Spctrl_1__iface {
  final int a;

  Spctrl_1__iface(this.a) {
    p('fixture.dart:304:3 Spctrl_1__iface');
  }
}

class Sqctrl_1__iface extends Spctrl_1__iface {
  Sqctrl_1__iface(super.a);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:318:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__iface(a).a;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:327:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Spctrl_1__field {
  final int a;

  Spctrl_1__field(this.a) {
    p('fixture.dart:337:3 Spctrl_1__field');
  }
}

class Sqctrl_1__field extends Spctrl_1__field {
  Sqctrl_1__field(super.a);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:350:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__field(a).a;
  sink(r);
}

class Spctrl_1__elem {
  final int a;

  Spctrl_1__elem(this.a) {
    p('fixture.dart:365:3 Spctrl_1__elem');
  }
}

class Sqctrl_1__elem extends Spctrl_1__elem {
  Sqctrl_1__elem(super.a);
}

void ctrl_1__elem() {
  p('fixture.dart:374:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__elem(a).a;
  sink(r);
}

class Spflow_superformal_arg_field_string__call {
  final String a;

  Spflow_superformal_arg_field_string__call(this.a) {
    p('fixture.dart:388:3 Spflow_superformal_arg_field_string__call');
  }
}

class Sqflow_superformal_arg_field_string__call extends Spflow_superformal_arg_field_string__call {
  Sqflow_superformal_arg_field_string__call(super.a);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:397:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__call(a).a;
  sinkString(r);
}

void flow_superformal_arg_field_string__call() {
  p('fixture.dart:405:6 flow_superformal_arg_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Spflow_superformal_arg_field_string__generic {
  final String a;

  Spflow_superformal_arg_field_string__generic(this.a) {
    p('fixture.dart:414:3 Spflow_superformal_arg_field_string__generic');
  }
}

class Sqflow_superformal_arg_field_string__generic extends Spflow_superformal_arg_field_string__generic {
  Sqflow_superformal_arg_field_string__generic(super.a);
}

void flow_superformal_arg_field_string__generic() {
  p('fixture.dart:423:6 flow_superformal_arg_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:429:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__generic(a).a;
  sinkString(r);
}

class Spflow_superformal_arg_field_string__file {
  final String a;

  Spflow_superformal_arg_field_string__file(this.a) {
    p('fixture.dart:441:3 Spflow_superformal_arg_field_string__file');
  }
}

class Sqflow_superformal_arg_field_string__file extends Spflow_superformal_arg_field_string__file {
  Sqflow_superformal_arg_field_string__file(super.a);
}

void flow_superformal_arg_field_string__file() {
  p('fixture.dart:450:6 flow_superformal_arg_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_superformal_arg_field_string__pkg() {
  p('fixture.dart:456:6 flow_superformal_arg_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Spflow_superformal_arg_field_string__closure {
  final String a;

  Spflow_superformal_arg_field_string__closure(this.a) {
    p('fixture.dart:465:3 Spflow_superformal_arg_field_string__closure');
  }
}

class Sqflow_superformal_arg_field_string__closure extends Spflow_superformal_arg_field_string__closure {
  Sqflow_superformal_arg_field_string__closure(super.a);
}

void flow_superformal_arg_field_string__closure() {
  p('fixture.dart:474:6 flow_superformal_arg_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:477:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Sqflow_superformal_arg_field_string__closure(a).a;
    sinkString(r);
  };
  ctxCl();
}

class Spflow_superformal_arg_field_string__iface {
  final String a;

  Spflow_superformal_arg_field_string__iface(this.a) {
    p('fixture.dart:490:3 Spflow_superformal_arg_field_string__iface');
  }
}

class Sqflow_superformal_arg_field_string__iface extends Spflow_superformal_arg_field_string__iface {
  Sqflow_superformal_arg_field_string__iface(super.a);
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:504:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Sqflow_superformal_arg_field_string__iface(a).a;
    sinkString(r);
  }
}

void flow_superformal_arg_field_string__iface() {
  p('fixture.dart:513:6 flow_superformal_arg_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Spflow_superformal_arg_field_string__field {
  final String a;

  Spflow_superformal_arg_field_string__field(this.a) {
    p('fixture.dart:523:3 Spflow_superformal_arg_field_string__field');
  }
}

class Sqflow_superformal_arg_field_string__field extends Spflow_superformal_arg_field_string__field {
  Sqflow_superformal_arg_field_string__field(super.a);
}

class CtxBoxSE {
  String f = "";
}

void flow_superformal_arg_field_string__field() {
  p('fixture.dart:536:6 flow_superformal_arg_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__field(a).a;
  sinkString(r);
}

class Spflow_superformal_arg_field_string__elem {
  final String a;

  Spflow_superformal_arg_field_string__elem(this.a) {
    p('fixture.dart:551:3 Spflow_superformal_arg_field_string__elem');
  }
}

class Sqflow_superformal_arg_field_string__elem extends Spflow_superformal_arg_field_string__elem {
  Sqflow_superformal_arg_field_string__elem(super.a);
}

void flow_superformal_arg_field_string__elem() {
  p('fixture.dart:560:6 flow_superformal_arg_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Sqflow_superformal_arg_field_string__elem(a).a;
  sinkString(r);
}

class Spctrl_2__call {
  final String a;

  Spctrl_2__call(this.a) {
    p('fixture.dart:574:3 Spctrl_2__call');
  }
}

class Sqctrl_2__call extends Spctrl_2__call {
  Sqctrl_2__call(super.a);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:583:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__call(a).a;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:591:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Spctrl_2__generic {
  final String a;

  Spctrl_2__generic(this.a) {
    p('fixture.dart:600:3 Spctrl_2__generic');
  }
}

class Sqctrl_2__generic extends Spctrl_2__generic {
  Sqctrl_2__generic(super.a);
}

void ctrl_2__generic() {
  p('fixture.dart:609:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:615:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__generic(a).a;
  sinkString(r);
}

class Spctrl_2__file {
  final String a;

  Spctrl_2__file(this.a) {
    p('fixture.dart:627:3 Spctrl_2__file');
  }
}

class Sqctrl_2__file extends Spctrl_2__file {
  Sqctrl_2__file(super.a);
}

void ctrl_2__file() {
  p('fixture.dart:636:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:642:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Spctrl_2__closure {
  final String a;

  Spctrl_2__closure(this.a) {
    p('fixture.dart:651:3 Spctrl_2__closure');
  }
}

class Sqctrl_2__closure extends Spctrl_2__closure {
  Sqctrl_2__closure(super.a);
}

void ctrl_2__closure() {
  p('fixture.dart:660:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:663:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Sqctrl_2__closure(a).a;
    sinkString(r);
  };
  ctxCl();
}

class Spctrl_2__iface {
  final String a;

  Spctrl_2__iface(this.a) {
    p('fixture.dart:676:3 Spctrl_2__iface');
  }
}

class Sqctrl_2__iface extends Spctrl_2__iface {
  Sqctrl_2__iface(super.a);
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:690:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Sqctrl_2__iface(a).a;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:699:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Spctrl_2__field {
  final String a;

  Spctrl_2__field(this.a) {
    p('fixture.dart:709:3 Spctrl_2__field');
  }
}

class Sqctrl_2__field extends Spctrl_2__field {
  Sqctrl_2__field(super.a);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:722:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__field(a).a;
  sinkString(r);
}

class Spctrl_2__elem {
  final String a;

  Spctrl_2__elem(this.a) {
    p('fixture.dart:737:3 Spctrl_2__elem');
  }
}

class Sqctrl_2__elem extends Spctrl_2__elem {
  Sqctrl_2__elem(super.a);
}

void ctrl_2__elem() {
  p('fixture.dart:746:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Sqctrl_2__elem(a).a;
  sinkString(r);
}

class Spflow_superformal_arg_field__mixin {
  final int a;

  Spflow_superformal_arg_field__mixin(this.a) {
    p('fixture.dart:760:3 Spflow_superformal_arg_field__mixin');
  }
}

class Sqflow_superformal_arg_field__mixin extends Spflow_superformal_arg_field__mixin {
  Sqflow_superformal_arg_field__mixin(super.a);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:770:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__mixin(a).a;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_superformal_arg_field__mixin() {
  p('fixture.dart:781:6 flow_superformal_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Spctrl_1__mixin {
  final int a;

  Spctrl_1__mixin(this.a) {
    p('fixture.dart:791:3 Spctrl_1__mixin');
  }
}

class Sqctrl_1__mixin extends Spctrl_1__mixin {
  Sqctrl_1__mixin(super.a);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:801:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__mixin(a).a;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:812:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Spflow_superformal_arg_field_string__mixin {
  final String a;

  Spflow_superformal_arg_field_string__mixin(this.a) {
    p('fixture.dart:822:3 Spflow_superformal_arg_field_string__mixin');
  }
}

class Sqflow_superformal_arg_field_string__mixin extends Spflow_superformal_arg_field_string__mixin {
  Sqflow_superformal_arg_field_string__mixin(super.a);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:832:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Sqflow_superformal_arg_field_string__mixin(a).a;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_superformal_arg_field_string__mixin() {
  p('fixture.dart:843:6 flow_superformal_arg_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Spctrl_2__mixin {
  final String a;

  Spctrl_2__mixin(this.a) {
    p('fixture.dart:853:3 Spctrl_2__mixin');
  }
}

class Sqctrl_2__mixin extends Spctrl_2__mixin {
  Sqctrl_2__mixin(super.a);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:863:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Sqctrl_2__mixin(a).a;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:874:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__call': flow_superformal_arg_field__call, 'flow_superformal_arg_field__generic': flow_superformal_arg_field__generic, 'flow_superformal_arg_field__file': flow_superformal_arg_field__file, 'flow_superformal_arg_field__pkg': flow_superformal_arg_field__pkg, 'flow_superformal_arg_field__closure': flow_superformal_arg_field__closure, 'flow_superformal_arg_field__iface': flow_superformal_arg_field__iface, 'flow_superformal_arg_field__field': flow_superformal_arg_field__field, 'flow_superformal_arg_field__elem': flow_superformal_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_superformal_arg_field_string__call': flow_superformal_arg_field_string__call, 'flow_superformal_arg_field_string__generic': flow_superformal_arg_field_string__generic, 'flow_superformal_arg_field_string__file': flow_superformal_arg_field_string__file, 'flow_superformal_arg_field_string__pkg': flow_superformal_arg_field_string__pkg, 'flow_superformal_arg_field_string__closure': flow_superformal_arg_field_string__closure, 'flow_superformal_arg_field_string__iface': flow_superformal_arg_field_string__iface, 'flow_superformal_arg_field_string__field': flow_superformal_arg_field_string__field, 'flow_superformal_arg_field_string__elem': flow_superformal_arg_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_superformal_arg_field__mixin': flow_superformal_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_superformal_arg_field_string__mixin': flow_superformal_arg_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
