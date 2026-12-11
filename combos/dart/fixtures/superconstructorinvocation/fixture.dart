import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Sbflow_super_call_arg_field__call {
  final int a;

  Sbflow_super_call_arg_field__call(this.a) {
    p('fixture.dart:16:3 Sbflow_super_call_arg_field__call');
  }
}

class Sdflow_super_call_arg_field__call extends Sbflow_super_call_arg_field__call {
  Sdflow_super_call_arg_field__call(int v)
      : super(v);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:26:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__call(a).a;
  sink(r);
}

void flow_super_call_arg_field__call() {
  p('fixture.dart:34:6 flow_super_call_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Sbflow_super_call_arg_field__generic {
  final int a;

  Sbflow_super_call_arg_field__generic(this.a) {
    p('fixture.dart:43:3 Sbflow_super_call_arg_field__generic');
  }
}

class Sdflow_super_call_arg_field__generic extends Sbflow_super_call_arg_field__generic {
  Sdflow_super_call_arg_field__generic(int v)
      : super(v);
}

void flow_super_call_arg_field__generic() {
  p('fixture.dart:53:6 flow_super_call_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__generic(a).a;
  sink(r);
}

class Sbflow_super_call_arg_field__file {
  final int a;

  Sbflow_super_call_arg_field__file(this.a) {
    p('fixture.dart:71:3 Sbflow_super_call_arg_field__file');
  }
}

class Sdflow_super_call_arg_field__file extends Sbflow_super_call_arg_field__file {
  Sdflow_super_call_arg_field__file(int v)
      : super(v);
}

void flow_super_call_arg_field__file() {
  p('fixture.dart:81:6 flow_super_call_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_super_call_arg_field__pkg() {
  p('fixture.dart:87:6 flow_super_call_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Sbflow_super_call_arg_field__closure {
  final int a;

  Sbflow_super_call_arg_field__closure(this.a) {
    p('fixture.dart:96:3 Sbflow_super_call_arg_field__closure');
  }
}

class Sdflow_super_call_arg_field__closure extends Sbflow_super_call_arg_field__closure {
  Sdflow_super_call_arg_field__closure(int v)
      : super(v);
}

void flow_super_call_arg_field__closure() {
  p('fixture.dart:106:6 flow_super_call_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Sbflow_super_call_arg_field__iface {
  final int a;

  Sbflow_super_call_arg_field__iface(this.a) {
    p('fixture.dart:122:3 Sbflow_super_call_arg_field__iface');
  }
}

class Sdflow_super_call_arg_field__iface extends Sbflow_super_call_arg_field__iface {
  Sdflow_super_call_arg_field__iface(int v)
      : super(v);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:137:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__iface(a).a;
    sink(r);
  }
}

void flow_super_call_arg_field__iface() {
  p('fixture.dart:146:6 flow_super_call_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Sbflow_super_call_arg_field__field {
  final int a;

  Sbflow_super_call_arg_field__field(this.a) {
    p('fixture.dart:156:3 Sbflow_super_call_arg_field__field');
  }
}

class Sdflow_super_call_arg_field__field extends Sbflow_super_call_arg_field__field {
  Sdflow_super_call_arg_field__field(int v)
      : super(v);
}

class CtxBoxE {
  int f = 0;
}

void flow_super_call_arg_field__field() {
  p('fixture.dart:170:6 flow_super_call_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__field(a).a;
  sink(r);
}

class Sbflow_super_call_arg_field__elem {
  final int a;

  Sbflow_super_call_arg_field__elem(this.a) {
    p('fixture.dart:185:3 Sbflow_super_call_arg_field__elem');
  }
}

class Sdflow_super_call_arg_field__elem extends Sbflow_super_call_arg_field__elem {
  Sdflow_super_call_arg_field__elem(int v)
      : super(v);
}

void flow_super_call_arg_field__elem() {
  p('fixture.dart:195:6 flow_super_call_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__elem(a).a;
  sink(r);
}

class Sbctrl_1__call {
  final int a;

  Sbctrl_1__call(this.a) {
    p('fixture.dart:209:3 Sbctrl_1__call');
  }
}

class Sdctrl_1__call extends Sbctrl_1__call {
  Sdctrl_1__call(int v)
      : super(v);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:219:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__call(a).a;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:227:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Sbctrl_1__generic {
  final int a;

  Sbctrl_1__generic(this.a) {
    p('fixture.dart:236:3 Sbctrl_1__generic');
  }
}

class Sdctrl_1__generic extends Sbctrl_1__generic {
  Sdctrl_1__generic(int v)
      : super(v);
}

void ctrl_1__generic() {
  p('fixture.dart:246:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:252:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__generic(a).a;
  sink(r);
}

class Sbctrl_1__file {
  final int a;

  Sbctrl_1__file(this.a) {
    p('fixture.dart:264:3 Sbctrl_1__file');
  }
}

class Sdctrl_1__file extends Sbctrl_1__file {
  Sdctrl_1__file(int v)
      : super(v);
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

class Sbctrl_1__closure {
  final int a;

  Sbctrl_1__closure(this.a) {
    p('fixture.dart:289:3 Sbctrl_1__closure');
  }
}

class Sdctrl_1__closure extends Sbctrl_1__closure {
  Sdctrl_1__closure(int v)
      : super(v);
}

void ctrl_1__closure() {
  p('fixture.dart:299:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:302:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Sbctrl_1__iface {
  final int a;

  Sbctrl_1__iface(this.a) {
    p('fixture.dart:315:3 Sbctrl_1__iface');
  }
}

class Sdctrl_1__iface extends Sbctrl_1__iface {
  Sdctrl_1__iface(int v)
      : super(v);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:330:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__iface(a).a;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:339:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Sbctrl_1__field {
  final int a;

  Sbctrl_1__field(this.a) {
    p('fixture.dart:349:3 Sbctrl_1__field');
  }
}

class Sdctrl_1__field extends Sbctrl_1__field {
  Sdctrl_1__field(int v)
      : super(v);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:363:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__field(a).a;
  sink(r);
}

class Sbctrl_1__elem {
  final int a;

  Sbctrl_1__elem(this.a) {
    p('fixture.dart:378:3 Sbctrl_1__elem');
  }
}

class Sdctrl_1__elem extends Sbctrl_1__elem {
  Sdctrl_1__elem(int v)
      : super(v);
}

void ctrl_1__elem() {
  p('fixture.dart:388:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__elem(a).a;
  sink(r);
}

class Sbflow_super_call_arg_field_string__call {
  final String a;

  Sbflow_super_call_arg_field_string__call(this.a) {
    p('fixture.dart:402:3 Sbflow_super_call_arg_field_string__call');
  }
}

class Sdflow_super_call_arg_field_string__call extends Sbflow_super_call_arg_field_string__call {
  Sdflow_super_call_arg_field_string__call(String v)
      : super(v);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:412:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__call(a).a;
  sinkString(r);
}

void flow_super_call_arg_field_string__call() {
  p('fixture.dart:420:6 flow_super_call_arg_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Sbflow_super_call_arg_field_string__generic {
  final String a;

  Sbflow_super_call_arg_field_string__generic(this.a) {
    p('fixture.dart:429:3 Sbflow_super_call_arg_field_string__generic');
  }
}

class Sdflow_super_call_arg_field_string__generic extends Sbflow_super_call_arg_field_string__generic {
  Sdflow_super_call_arg_field_string__generic(String v)
      : super(v);
}

void flow_super_call_arg_field_string__generic() {
  p('fixture.dart:439:6 flow_super_call_arg_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:445:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__generic(a).a;
  sinkString(r);
}

class Sbflow_super_call_arg_field_string__file {
  final String a;

  Sbflow_super_call_arg_field_string__file(this.a) {
    p('fixture.dart:457:3 Sbflow_super_call_arg_field_string__file');
  }
}

class Sdflow_super_call_arg_field_string__file extends Sbflow_super_call_arg_field_string__file {
  Sdflow_super_call_arg_field_string__file(String v)
      : super(v);
}

void flow_super_call_arg_field_string__file() {
  p('fixture.dart:467:6 flow_super_call_arg_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_super_call_arg_field_string__pkg() {
  p('fixture.dart:473:6 flow_super_call_arg_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Sbflow_super_call_arg_field_string__closure {
  final String a;

  Sbflow_super_call_arg_field_string__closure(this.a) {
    p('fixture.dart:482:3 Sbflow_super_call_arg_field_string__closure');
  }
}

class Sdflow_super_call_arg_field_string__closure extends Sbflow_super_call_arg_field_string__closure {
  Sdflow_super_call_arg_field_string__closure(String v)
      : super(v);
}

void flow_super_call_arg_field_string__closure() {
  p('fixture.dart:492:6 flow_super_call_arg_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:495:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Sdflow_super_call_arg_field_string__closure(a).a;
    sinkString(r);
  };
  ctxCl();
}

class Sbflow_super_call_arg_field_string__iface {
  final String a;

  Sbflow_super_call_arg_field_string__iface(this.a) {
    p('fixture.dart:508:3 Sbflow_super_call_arg_field_string__iface');
  }
}

class Sdflow_super_call_arg_field_string__iface extends Sbflow_super_call_arg_field_string__iface {
  Sdflow_super_call_arg_field_string__iface(String v)
      : super(v);
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:523:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Sdflow_super_call_arg_field_string__iface(a).a;
    sinkString(r);
  }
}

void flow_super_call_arg_field_string__iface() {
  p('fixture.dart:532:6 flow_super_call_arg_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Sbflow_super_call_arg_field_string__field {
  final String a;

  Sbflow_super_call_arg_field_string__field(this.a) {
    p('fixture.dart:542:3 Sbflow_super_call_arg_field_string__field');
  }
}

class Sdflow_super_call_arg_field_string__field extends Sbflow_super_call_arg_field_string__field {
  Sdflow_super_call_arg_field_string__field(String v)
      : super(v);
}

class CtxBoxSE {
  String f = "";
}

void flow_super_call_arg_field_string__field() {
  p('fixture.dart:556:6 flow_super_call_arg_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__field(a).a;
  sinkString(r);
}

class Sbflow_super_call_arg_field_string__elem {
  final String a;

  Sbflow_super_call_arg_field_string__elem(this.a) {
    p('fixture.dart:571:3 Sbflow_super_call_arg_field_string__elem');
  }
}

class Sdflow_super_call_arg_field_string__elem extends Sbflow_super_call_arg_field_string__elem {
  Sdflow_super_call_arg_field_string__elem(String v)
      : super(v);
}

void flow_super_call_arg_field_string__elem() {
  p('fixture.dart:581:6 flow_super_call_arg_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Sdflow_super_call_arg_field_string__elem(a).a;
  sinkString(r);
}

class Sbctrl_2__call {
  final String a;

  Sbctrl_2__call(this.a) {
    p('fixture.dart:595:3 Sbctrl_2__call');
  }
}

class Sdctrl_2__call extends Sbctrl_2__call {
  Sdctrl_2__call(String v)
      : super(v);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:605:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__call(a).a;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:613:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Sbctrl_2__generic {
  final String a;

  Sbctrl_2__generic(this.a) {
    p('fixture.dart:622:3 Sbctrl_2__generic');
  }
}

class Sdctrl_2__generic extends Sbctrl_2__generic {
  Sdctrl_2__generic(String v)
      : super(v);
}

void ctrl_2__generic() {
  p('fixture.dart:632:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:638:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__generic(a).a;
  sinkString(r);
}

class Sbctrl_2__file {
  final String a;

  Sbctrl_2__file(this.a) {
    p('fixture.dart:650:3 Sbctrl_2__file');
  }
}

class Sdctrl_2__file extends Sbctrl_2__file {
  Sdctrl_2__file(String v)
      : super(v);
}

void ctrl_2__file() {
  p('fixture.dart:660:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:666:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Sbctrl_2__closure {
  final String a;

  Sbctrl_2__closure(this.a) {
    p('fixture.dart:675:3 Sbctrl_2__closure');
  }
}

class Sdctrl_2__closure extends Sbctrl_2__closure {
  Sdctrl_2__closure(String v)
      : super(v);
}

void ctrl_2__closure() {
  p('fixture.dart:685:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:688:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Sdctrl_2__closure(a).a;
    sinkString(r);
  };
  ctxCl();
}

class Sbctrl_2__iface {
  final String a;

  Sbctrl_2__iface(this.a) {
    p('fixture.dart:701:3 Sbctrl_2__iface');
  }
}

class Sdctrl_2__iface extends Sbctrl_2__iface {
  Sdctrl_2__iface(String v)
      : super(v);
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:716:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Sdctrl_2__iface(a).a;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:725:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Sbctrl_2__field {
  final String a;

  Sbctrl_2__field(this.a) {
    p('fixture.dart:735:3 Sbctrl_2__field');
  }
}

class Sdctrl_2__field extends Sbctrl_2__field {
  Sdctrl_2__field(String v)
      : super(v);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:749:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__field(a).a;
  sinkString(r);
}

class Sbctrl_2__elem {
  final String a;

  Sbctrl_2__elem(this.a) {
    p('fixture.dart:764:3 Sbctrl_2__elem');
  }
}

class Sdctrl_2__elem extends Sbctrl_2__elem {
  Sdctrl_2__elem(String v)
      : super(v);
}

void ctrl_2__elem() {
  p('fixture.dart:774:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Sdctrl_2__elem(a).a;
  sinkString(r);
}

class Sbflow_super_call_arg_field__mixin {
  final int a;

  Sbflow_super_call_arg_field__mixin(this.a) {
    p('fixture.dart:788:3 Sbflow_super_call_arg_field__mixin');
  }
}

class Sdflow_super_call_arg_field__mixin extends Sbflow_super_call_arg_field__mixin {
  Sdflow_super_call_arg_field__mixin(int v)
      : super(v);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:799:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__mixin(a).a;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_super_call_arg_field__mixin() {
  p('fixture.dart:810:6 flow_super_call_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Sbctrl_1__mixin {
  final int a;

  Sbctrl_1__mixin(this.a) {
    p('fixture.dart:820:3 Sbctrl_1__mixin');
  }
}

class Sdctrl_1__mixin extends Sbctrl_1__mixin {
  Sdctrl_1__mixin(int v)
      : super(v);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:831:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__mixin(a).a;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:842:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Sbflow_super_call_arg_field_string__mixin {
  final String a;

  Sbflow_super_call_arg_field_string__mixin(this.a) {
    p('fixture.dart:852:3 Sbflow_super_call_arg_field_string__mixin');
  }
}

class Sdflow_super_call_arg_field_string__mixin extends Sbflow_super_call_arg_field_string__mixin {
  Sdflow_super_call_arg_field_string__mixin(String v)
      : super(v);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:863:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Sdflow_super_call_arg_field_string__mixin(a).a;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_super_call_arg_field_string__mixin() {
  p('fixture.dart:874:6 flow_super_call_arg_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Sbctrl_2__mixin {
  final String a;

  Sbctrl_2__mixin(this.a) {
    p('fixture.dart:884:3 Sbctrl_2__mixin');
  }
}

class Sdctrl_2__mixin extends Sbctrl_2__mixin {
  Sdctrl_2__mixin(String v)
      : super(v);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:895:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Sdctrl_2__mixin(a).a;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:906:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field__call': flow_super_call_arg_field__call, 'flow_super_call_arg_field__generic': flow_super_call_arg_field__generic, 'flow_super_call_arg_field__file': flow_super_call_arg_field__file, 'flow_super_call_arg_field__pkg': flow_super_call_arg_field__pkg, 'flow_super_call_arg_field__closure': flow_super_call_arg_field__closure, 'flow_super_call_arg_field__iface': flow_super_call_arg_field__iface, 'flow_super_call_arg_field__field': flow_super_call_arg_field__field, 'flow_super_call_arg_field__elem': flow_super_call_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_super_call_arg_field_string__call': flow_super_call_arg_field_string__call, 'flow_super_call_arg_field_string__generic': flow_super_call_arg_field_string__generic, 'flow_super_call_arg_field_string__file': flow_super_call_arg_field_string__file, 'flow_super_call_arg_field_string__pkg': flow_super_call_arg_field_string__pkg, 'flow_super_call_arg_field_string__closure': flow_super_call_arg_field_string__closure, 'flow_super_call_arg_field_string__iface': flow_super_call_arg_field_string__iface, 'flow_super_call_arg_field_string__field': flow_super_call_arg_field_string__field, 'flow_super_call_arg_field_string__elem': flow_super_call_arg_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_super_call_arg_field__mixin': flow_super_call_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_super_call_arg_field_string__mixin': flow_super_call_arg_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
