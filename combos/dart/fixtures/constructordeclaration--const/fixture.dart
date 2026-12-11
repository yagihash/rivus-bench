import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Kflow_const_arg_getter__call {
  final int a;
  final int b;
  const Kflow_const_arg_getter__call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:18:11 Kflow_const_arg_getter__call.sum');
    return a + b;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:24:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__call(a).sum;
  sink(r);
}

void flow_const_arg_getter__call() {
  p('fixture.dart:32:6 flow_const_arg_getter__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Kflow_const_arg_getter__generic {
  final int a;
  final int b;
  const Kflow_const_arg_getter__generic(this.a) : b = 0;

  int get sum {
    p('fixture.dart:43:11 Kflow_const_arg_getter__generic.sum');
    return a + b;
  }
}

void flow_const_arg_getter__generic() {
  p('fixture.dart:49:6 flow_const_arg_getter__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:55:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__generic(a).sum;
  sink(r);
}

class Kflow_const_arg_getter__file {
  final int a;
  final int b;
  const Kflow_const_arg_getter__file(this.a) : b = 0;

  int get sum {
    p('fixture.dart:69:11 Kflow_const_arg_getter__file.sum');
    return a + b;
  }
}

void flow_const_arg_getter__file() {
  p('fixture.dart:75:6 flow_const_arg_getter__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_const_arg_getter__pkg() {
  p('fixture.dart:81:6 flow_const_arg_getter__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Kflow_const_arg_getter__closure {
  final int a;
  final int b;
  const Kflow_const_arg_getter__closure(this.a) : b = 0;

  int get sum {
    p('fixture.dart:92:11 Kflow_const_arg_getter__closure.sum');
    return a + b;
  }
}

void flow_const_arg_getter__closure() {
  p('fixture.dart:98:6 flow_const_arg_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:101:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__closure(a).sum;
    sink(r);
  };
  ctxCl();
}

class Kflow_const_arg_getter__iface {
  final int a;
  final int b;
  const Kflow_const_arg_getter__iface(this.a) : b = 0;

  int get sum {
    p('fixture.dart:116:11 Kflow_const_arg_getter__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:127:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__iface(a).sum;
    sink(r);
  }
}

void flow_const_arg_getter__iface() {
  p('fixture.dart:136:6 flow_const_arg_getter__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Kflow_const_arg_getter__field {
  final int a;
  final int b;
  const Kflow_const_arg_getter__field(this.a) : b = 0;

  int get sum {
    p('fixture.dart:148:11 Kflow_const_arg_getter__field.sum');
    return a + b;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_const_arg_getter__field() {
  p('fixture.dart:158:6 flow_const_arg_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__field(a).sum;
  sink(r);
}

class Kflow_const_arg_getter__elem {
  final int a;
  final int b;
  const Kflow_const_arg_getter__elem(this.a) : b = 0;

  int get sum {
    p('fixture.dart:175:11 Kflow_const_arg_getter__elem.sum');
    return a + b;
  }
}

void flow_const_arg_getter__elem() {
  p('fixture.dart:181:6 flow_const_arg_getter__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__elem(a).sum;
  sink(r);
}

class Kctrl_1__call {
  final int a;
  final int b;
  const Kctrl_1__call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:197:11 Kctrl_1__call.sum');
    return a + b;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:203:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__call(a).sum;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:211:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Kctrl_1__generic {
  final int a;
  final int b;
  const Kctrl_1__generic(this.a) : b = 0;

  int get sum {
    p('fixture.dart:222:11 Kctrl_1__generic.sum');
    return a + b;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:228:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:234:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__generic(a).sum;
  sink(r);
}

class Kctrl_1__file {
  final int a;
  final int b;
  const Kctrl_1__file(this.a) : b = 0;

  int get sum {
    p('fixture.dart:248:11 Kctrl_1__file.sum');
    return a + b;
  }
}

void ctrl_1__file() {
  p('fixture.dart:254:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:260:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Kctrl_1__closure {
  final int a;
  final int b;
  const Kctrl_1__closure(this.a) : b = 0;

  int get sum {
    p('fixture.dart:271:11 Kctrl_1__closure.sum');
    return a + b;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:277:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:280:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__closure(a).sum;
    sink(r);
  };
  ctxCl();
}

class Kctrl_1__iface {
  final int a;
  final int b;
  const Kctrl_1__iface(this.a) : b = 0;

  int get sum {
    p('fixture.dart:295:11 Kctrl_1__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:306:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__iface(a).sum;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:315:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Kctrl_1__field {
  final int a;
  final int b;
  const Kctrl_1__field(this.a) : b = 0;

  int get sum {
    p('fixture.dart:327:11 Kctrl_1__field.sum');
    return a + b;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:337:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__field(a).sum;
  sink(r);
}

class Kctrl_1__elem {
  final int a;
  final int b;
  const Kctrl_1__elem(this.a) : b = 0;

  int get sum {
    p('fixture.dart:354:11 Kctrl_1__elem.sum');
    return a + b;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:360:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__elem(a).sum;
  sink(r);
}

class Kflow_const_arg_getter_string__call {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__call(this.a) : b = "";

  String get sum {
    p('fixture.dart:376:14 Kflow_const_arg_getter_string__call.sum');
    return a + b;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:382:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__call(a).sum;
  sinkString(r);
}

void flow_const_arg_getter_string__call() {
  p('fixture.dart:390:6 flow_const_arg_getter_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Kflow_const_arg_getter_string__generic {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__generic(this.a) : b = "";

  String get sum {
    p('fixture.dart:401:14 Kflow_const_arg_getter_string__generic.sum');
    return a + b;
  }
}

void flow_const_arg_getter_string__generic() {
  p('fixture.dart:407:6 flow_const_arg_getter_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:413:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__generic(a).sum;
  sinkString(r);
}

class Kflow_const_arg_getter_string__file {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__file(this.a) : b = "";

  String get sum {
    p('fixture.dart:427:14 Kflow_const_arg_getter_string__file.sum');
    return a + b;
  }
}

void flow_const_arg_getter_string__file() {
  p('fixture.dart:433:6 flow_const_arg_getter_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_const_arg_getter_string__pkg() {
  p('fixture.dart:439:6 flow_const_arg_getter_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Kflow_const_arg_getter_string__closure {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__closure(this.a) : b = "";

  String get sum {
    p('fixture.dart:450:14 Kflow_const_arg_getter_string__closure.sum');
    return a + b;
  }
}

void flow_const_arg_getter_string__closure() {
  p('fixture.dart:456:6 flow_const_arg_getter_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:459:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final r = Kflow_const_arg_getter_string__closure(a).sum;
    sinkString(r);
  };
  ctxCl();
}

class Kflow_const_arg_getter_string__iface {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__iface(this.a) : b = "";

  String get sum {
    p('fixture.dart:474:14 Kflow_const_arg_getter_string__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:485:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Kflow_const_arg_getter_string__iface(a).sum;
    sinkString(r);
  }
}

void flow_const_arg_getter_string__iface() {
  p('fixture.dart:494:6 flow_const_arg_getter_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Kflow_const_arg_getter_string__field {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__field(this.a) : b = "";

  String get sum {
    p('fixture.dart:506:14 Kflow_const_arg_getter_string__field.sum');
    return a + b;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_const_arg_getter_string__field() {
  p('fixture.dart:516:6 flow_const_arg_getter_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__field(a).sum;
  sinkString(r);
}

class Kflow_const_arg_getter_string__elem {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__elem(this.a) : b = "";

  String get sum {
    p('fixture.dart:533:14 Kflow_const_arg_getter_string__elem.sum');
    return a + b;
  }
}

void flow_const_arg_getter_string__elem() {
  p('fixture.dart:539:6 flow_const_arg_getter_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__elem(a).sum;
  sinkString(r);
}

class Kctrl_2__call {
  final String a;
  final String b;
  const Kctrl_2__call(this.a) : b = "";

  String get sum {
    p('fixture.dart:555:14 Kctrl_2__call.sum');
    return a + b;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:561:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__call(a).sum;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:569:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Kctrl_2__generic {
  final String a;
  final String b;
  const Kctrl_2__generic(this.a) : b = "";

  String get sum {
    p('fixture.dart:580:14 Kctrl_2__generic.sum');
    return a + b;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:586:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:592:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__generic(a).sum;
  sinkString(r);
}

class Kctrl_2__file {
  final String a;
  final String b;
  const Kctrl_2__file(this.a) : b = "";

  String get sum {
    p('fixture.dart:606:14 Kctrl_2__file.sum');
    return a + b;
  }
}

void ctrl_2__file() {
  p('fixture.dart:612:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:618:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Kctrl_2__closure {
  final String a;
  final String b;
  const Kctrl_2__closure(this.a) : b = "";

  String get sum {
    p('fixture.dart:629:14 Kctrl_2__closure.sum');
    return a + b;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:635:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:638:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final r = Kctrl_2__closure(a).sum;
    sinkString(r);
  };
  ctxCl();
}

class Kctrl_2__iface {
  final String a;
  final String b;
  const Kctrl_2__iface(this.a) : b = "";

  String get sum {
    p('fixture.dart:653:14 Kctrl_2__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:664:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Kctrl_2__iface(a).sum;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:673:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Kctrl_2__field {
  final String a;
  final String b;
  const Kctrl_2__field(this.a) : b = "";

  String get sum {
    p('fixture.dart:685:14 Kctrl_2__field.sum');
    return a + b;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:695:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__field(a).sum;
  sinkString(r);
}

class Kctrl_2__elem {
  final String a;
  final String b;
  const Kctrl_2__elem(this.a) : b = "";

  String get sum {
    p('fixture.dart:712:14 Kctrl_2__elem.sum');
    return a + b;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:718:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__elem(a).sum;
  sinkString(r);
}

class Kflow_const_arg_getter__mixin {
  final int a;
  final int b;
  const Kflow_const_arg_getter__mixin(this.a) : b = 0;

  int get sum {
    p('fixture.dart:734:11 Kflow_const_arg_getter__mixin.sum');
    return a + b;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:741:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__mixin(a).sum;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_const_arg_getter__mixin() {
  p('fixture.dart:752:6 flow_const_arg_getter__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Kctrl_1__mixin {
  final int a;
  final int b;
  const Kctrl_1__mixin(this.a) : b = 0;

  int get sum {
    p('fixture.dart:764:11 Kctrl_1__mixin.sum');
    return a + b;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:771:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__mixin(a).sum;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:782:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Kflow_const_arg_getter_string__mixin {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__mixin(this.a) : b = "";

  String get sum {
    p('fixture.dart:794:14 Kflow_const_arg_getter_string__mixin.sum');
    return a + b;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:801:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final r = Kflow_const_arg_getter_string__mixin(a).sum;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_const_arg_getter_string__mixin() {
  p('fixture.dart:812:6 flow_const_arg_getter_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Kctrl_2__mixin {
  final String a;
  final String b;
  const Kctrl_2__mixin(this.a) : b = "";

  String get sum {
    p('fixture.dart:824:14 Kctrl_2__mixin.sum');
    return a + b;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:831:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final r = Kctrl_2__mixin(a).sum;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:842:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter__call': flow_const_arg_getter__call, 'flow_const_arg_getter__generic': flow_const_arg_getter__generic, 'flow_const_arg_getter__file': flow_const_arg_getter__file, 'flow_const_arg_getter__pkg': flow_const_arg_getter__pkg, 'flow_const_arg_getter__closure': flow_const_arg_getter__closure, 'flow_const_arg_getter__iface': flow_const_arg_getter__iface, 'flow_const_arg_getter__field': flow_const_arg_getter__field, 'flow_const_arg_getter__elem': flow_const_arg_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_const_arg_getter_string__call': flow_const_arg_getter_string__call, 'flow_const_arg_getter_string__generic': flow_const_arg_getter_string__generic, 'flow_const_arg_getter_string__file': flow_const_arg_getter_string__file, 'flow_const_arg_getter_string__pkg': flow_const_arg_getter_string__pkg, 'flow_const_arg_getter_string__closure': flow_const_arg_getter_string__closure, 'flow_const_arg_getter_string__iface': flow_const_arg_getter_string__iface, 'flow_const_arg_getter_string__field': flow_const_arg_getter_string__field, 'flow_const_arg_getter_string__elem': flow_const_arg_getter_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_const_arg_getter__mixin': flow_const_arg_getter__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_const_arg_getter_string__mixin': flow_const_arg_getter_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
