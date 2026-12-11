import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_call__call {
  final int n;
  Dshflow_static_call__call(this.n);
  static Dshflow_static_call__call make(int n) {
    p('fixture.dart:16:36 Dshflow_static_call__call.make');
    final r = Dshflow_static_call__call(n);
    return r;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:23:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__call b = .make(a);
  sink(b.n);
}

void flow_static_call__call() {
  p('fixture.dart:31:6 flow_static_call__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Dshflow_static_call__generic {
  final int n;
  Dshflow_static_call__generic(this.n);
  static Dshflow_static_call__generic make(int n) {
    p('fixture.dart:40:39 Dshflow_static_call__generic.make');
    final r = Dshflow_static_call__generic(n);
    return r;
  }
}

void flow_static_call__generic() {
  p('fixture.dart:47:6 flow_static_call__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__generic b = .make(a);
  sink(b.n);
}

class Dshflow_static_call__file {
  final int n;
  Dshflow_static_call__file(this.n);
  static Dshflow_static_call__file make(int n) {
    p('fixture.dart:65:36 Dshflow_static_call__file.make');
    final r = Dshflow_static_call__file(n);
    return r;
  }
}

void flow_static_call__file() {
  p('fixture.dart:72:6 flow_static_call__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_static_call__pkg() {
  p('fixture.dart:78:6 flow_static_call__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Dshflow_static_call__closure {
  final int n;
  Dshflow_static_call__closure(this.n);
  static Dshflow_static_call__closure make(int n) {
    p('fixture.dart:87:39 Dshflow_static_call__closure.make');
    final r = Dshflow_static_call__closure(n);
    return r;
  }
}

void flow_static_call__closure() {
  p('fixture.dart:94:6 flow_static_call__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__closure b = .make(a);
    sink(b.n);
  };
  ctxCl();
}

class Dshflow_static_call__iface {
  final int n;
  Dshflow_static_call__iface(this.n);
  static Dshflow_static_call__iface make(int n) {
    p('fixture.dart:110:37 Dshflow_static_call__iface.make');
    final r = Dshflow_static_call__iface(n);
    return r;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:122:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__iface b = .make(a);
    sink(b.n);
  }
}

void flow_static_call__iface() {
  p('fixture.dart:131:6 flow_static_call__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Dshflow_static_call__field {
  final int n;
  Dshflow_static_call__field(this.n);
  static Dshflow_static_call__field make(int n) {
    p('fixture.dart:141:37 Dshflow_static_call__field.make');
    final r = Dshflow_static_call__field(n);
    return r;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_static_call__field() {
  p('fixture.dart:152:6 flow_static_call__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__field b = .make(a);
  sink(b.n);
}

class Dshflow_static_call__elem {
  final int n;
  Dshflow_static_call__elem(this.n);
  static Dshflow_static_call__elem make(int n) {
    p('fixture.dart:167:36 Dshflow_static_call__elem.make');
    final r = Dshflow_static_call__elem(n);
    return r;
  }
}

void flow_static_call__elem() {
  p('fixture.dart:174:6 flow_static_call__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__elem b = .make(a);
  sink(b.n);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
  static Dshctrl_1__call make(int n) {
    p('fixture.dart:188:26 Dshctrl_1__call.make');
    final r = Dshctrl_1__call(n);
    return r;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:195:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__call b = .make(a);
  sink(b.n);
}

void ctrl_1__call() {
  p('fixture.dart:203:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
  static Dshctrl_1__generic make(int n) {
    p('fixture.dart:212:29 Dshctrl_1__generic.make');
    final r = Dshctrl_1__generic(n);
    return r;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:219:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:225:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__generic b = .make(a);
  sink(b.n);
}

class Dshctrl_1__file {
  final int n;
  Dshctrl_1__file(this.n);
  static Dshctrl_1__file make(int n) {
    p('fixture.dart:237:26 Dshctrl_1__file.make');
    final r = Dshctrl_1__file(n);
    return r;
  }
}

void ctrl_1__file() {
  p('fixture.dart:244:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:250:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
  static Dshctrl_1__closure make(int n) {
    p('fixture.dart:259:29 Dshctrl_1__closure.make');
    final r = Dshctrl_1__closure(n);
    return r;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:266:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:269:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__closure b = .make(a);
    sink(b.n);
  };
  ctxCl();
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
  static Dshctrl_1__iface make(int n) {
    p('fixture.dart:282:27 Dshctrl_1__iface.make');
    final r = Dshctrl_1__iface(n);
    return r;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:294:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__iface b = .make(a);
    sink(b.n);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:303:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
  static Dshctrl_1__field make(int n) {
    p('fixture.dart:313:27 Dshctrl_1__field.make');
    final r = Dshctrl_1__field(n);
    return r;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:324:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__field b = .make(a);
  sink(b.n);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
  static Dshctrl_1__elem make(int n) {
    p('fixture.dart:339:26 Dshctrl_1__elem.make');
    final r = Dshctrl_1__elem(n);
    return r;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:346:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__elem b = .make(a);
  sink(b.n);
}

class Dshflow_static_call_string__call {
  final String n;
  Dshflow_static_call_string__call(this.n);
  static Dshflow_static_call_string__call make(String n) {
    p('fixture.dart:360:43 Dshflow_static_call_string__call.make');
    final r = Dshflow_static_call_string__call(n);
    return r;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:367:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__call b = .make(a);
  sinkString(b.n);
}

void flow_static_call_string__call() {
  p('fixture.dart:375:6 flow_static_call_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Dshflow_static_call_string__generic {
  final String n;
  Dshflow_static_call_string__generic(this.n);
  static Dshflow_static_call_string__generic make(String n) {
    p('fixture.dart:384:46 Dshflow_static_call_string__generic.make');
    final r = Dshflow_static_call_string__generic(n);
    return r;
  }
}

void flow_static_call_string__generic() {
  p('fixture.dart:391:6 flow_static_call_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:397:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__generic b = .make(a);
  sinkString(b.n);
}

class Dshflow_static_call_string__file {
  final String n;
  Dshflow_static_call_string__file(this.n);
  static Dshflow_static_call_string__file make(String n) {
    p('fixture.dart:409:43 Dshflow_static_call_string__file.make');
    final r = Dshflow_static_call_string__file(n);
    return r;
  }
}

void flow_static_call_string__file() {
  p('fixture.dart:416:6 flow_static_call_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_static_call_string__pkg() {
  p('fixture.dart:422:6 flow_static_call_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Dshflow_static_call_string__closure {
  final String n;
  Dshflow_static_call_string__closure(this.n);
  static Dshflow_static_call_string__closure make(String n) {
    p('fixture.dart:431:46 Dshflow_static_call_string__closure.make');
    final r = Dshflow_static_call_string__closure(n);
    return r;
  }
}

void flow_static_call_string__closure() {
  p('fixture.dart:438:6 flow_static_call_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:441:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final Dshflow_static_call_string__closure b = .make(a);
    sinkString(b.n);
  };
  ctxCl();
}

class Dshflow_static_call_string__iface {
  final String n;
  Dshflow_static_call_string__iface(this.n);
  static Dshflow_static_call_string__iface make(String n) {
    p('fixture.dart:454:44 Dshflow_static_call_string__iface.make');
    final r = Dshflow_static_call_string__iface(n);
    return r;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:466:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final Dshflow_static_call_string__iface b = .make(a);
    sinkString(b.n);
  }
}

void flow_static_call_string__iface() {
  p('fixture.dart:475:6 flow_static_call_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Dshflow_static_call_string__field {
  final String n;
  Dshflow_static_call_string__field(this.n);
  static Dshflow_static_call_string__field make(String n) {
    p('fixture.dart:485:44 Dshflow_static_call_string__field.make');
    final r = Dshflow_static_call_string__field(n);
    return r;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_static_call_string__field() {
  p('fixture.dart:496:6 flow_static_call_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__field b = .make(a);
  sinkString(b.n);
}

class Dshflow_static_call_string__elem {
  final String n;
  Dshflow_static_call_string__elem(this.n);
  static Dshflow_static_call_string__elem make(String n) {
    p('fixture.dart:511:43 Dshflow_static_call_string__elem.make');
    final r = Dshflow_static_call_string__elem(n);
    return r;
  }
}

void flow_static_call_string__elem() {
  p('fixture.dart:518:6 flow_static_call_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__elem b = .make(a);
  sinkString(b.n);
}

class Dshctrl_2__call {
  final String n;
  Dshctrl_2__call(this.n);
  static Dshctrl_2__call make(String n) {
    p('fixture.dart:532:26 Dshctrl_2__call.make');
    final r = Dshctrl_2__call(n);
    return r;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:539:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__call b = .make(a);
  sinkString(b.n);
}

void ctrl_2__call() {
  p('fixture.dart:547:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Dshctrl_2__generic {
  final String n;
  Dshctrl_2__generic(this.n);
  static Dshctrl_2__generic make(String n) {
    p('fixture.dart:556:29 Dshctrl_2__generic.make');
    final r = Dshctrl_2__generic(n);
    return r;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:563:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:569:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__generic b = .make(a);
  sinkString(b.n);
}

class Dshctrl_2__file {
  final String n;
  Dshctrl_2__file(this.n);
  static Dshctrl_2__file make(String n) {
    p('fixture.dart:581:26 Dshctrl_2__file.make');
    final r = Dshctrl_2__file(n);
    return r;
  }
}

void ctrl_2__file() {
  p('fixture.dart:588:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:594:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Dshctrl_2__closure {
  final String n;
  Dshctrl_2__closure(this.n);
  static Dshctrl_2__closure make(String n) {
    p('fixture.dart:603:29 Dshctrl_2__closure.make');
    final r = Dshctrl_2__closure(n);
    return r;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:610:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:613:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final Dshctrl_2__closure b = .make(a);
    sinkString(b.n);
  };
  ctxCl();
}

class Dshctrl_2__iface {
  final String n;
  Dshctrl_2__iface(this.n);
  static Dshctrl_2__iface make(String n) {
    p('fixture.dart:626:27 Dshctrl_2__iface.make');
    final r = Dshctrl_2__iface(n);
    return r;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:638:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final Dshctrl_2__iface b = .make(a);
    sinkString(b.n);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:647:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Dshctrl_2__field {
  final String n;
  Dshctrl_2__field(this.n);
  static Dshctrl_2__field make(String n) {
    p('fixture.dart:657:27 Dshctrl_2__field.make');
    final r = Dshctrl_2__field(n);
    return r;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:668:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__field b = .make(a);
  sinkString(b.n);
}

class Dshctrl_2__elem {
  final String n;
  Dshctrl_2__elem(this.n);
  static Dshctrl_2__elem make(String n) {
    p('fixture.dart:683:26 Dshctrl_2__elem.make');
    final r = Dshctrl_2__elem(n);
    return r;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:690:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__elem b = .make(a);
  sinkString(b.n);
}

class Dshflow_static_call__mixin {
  final int n;
  Dshflow_static_call__mixin(this.n);
  static Dshflow_static_call__mixin make(int n) {
    p('fixture.dart:704:37 Dshflow_static_call__mixin.make');
    final r = Dshflow_static_call__mixin(n);
    return r;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:712:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__mixin b = .make(a);
    sink(b.n);
  }
}

class CtxHostE with CtxMixinE {}

void flow_static_call__mixin() {
  p('fixture.dart:723:6 flow_static_call__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Dshctrl_1__mixin {
  final int n;
  Dshctrl_1__mixin(this.n);
  static Dshctrl_1__mixin make(int n) {
    p('fixture.dart:733:27 Dshctrl_1__mixin.make');
    final r = Dshctrl_1__mixin(n);
    return r;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:741:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__mixin b = .make(a);
    sink(b.n);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:752:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Dshflow_static_call_string__mixin {
  final String n;
  Dshflow_static_call_string__mixin(this.n);
  static Dshflow_static_call_string__mixin make(String n) {
    p('fixture.dart:762:44 Dshflow_static_call_string__mixin.make');
    final r = Dshflow_static_call_string__mixin(n);
    return r;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:770:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final Dshflow_static_call_string__mixin b = .make(a);
    sinkString(b.n);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_static_call_string__mixin() {
  p('fixture.dart:781:6 flow_static_call_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Dshctrl_2__mixin {
  final String n;
  Dshctrl_2__mixin(this.n);
  static Dshctrl_2__mixin make(String n) {
    p('fixture.dart:791:27 Dshctrl_2__mixin.make');
    final r = Dshctrl_2__mixin(n);
    return r;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:799:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final Dshctrl_2__mixin b = .make(a);
    sinkString(b.n);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:810:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__call': flow_static_call__call, 'flow_static_call__generic': flow_static_call__generic, 'flow_static_call__file': flow_static_call__file, 'flow_static_call__pkg': flow_static_call__pkg, 'flow_static_call__closure': flow_static_call__closure, 'flow_static_call__iface': flow_static_call__iface, 'flow_static_call__field': flow_static_call__field, 'flow_static_call__elem': flow_static_call__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_static_call_string__call': flow_static_call_string__call, 'flow_static_call_string__generic': flow_static_call_string__generic, 'flow_static_call_string__file': flow_static_call_string__file, 'flow_static_call_string__pkg': flow_static_call_string__pkg, 'flow_static_call_string__closure': flow_static_call_string__closure, 'flow_static_call_string__iface': flow_static_call_string__iface, 'flow_static_call_string__field': flow_static_call_string__field, 'flow_static_call_string__elem': flow_static_call_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_static_call__mixin': flow_static_call__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_static_call_string__mixin': flow_static_call_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
