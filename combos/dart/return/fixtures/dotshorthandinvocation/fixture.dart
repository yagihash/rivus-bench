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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:23:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__call b = .make(a);
  return b.n;
}

void flow_static_call__call() {
  p('fixture.dart:31:6 flow_static_call__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Dshflow_static_call__generic {
  final int n;
  Dshflow_static_call__generic(this.n);
  static Dshflow_static_call__generic make(int n) {
    p('fixture.dart:41:39 Dshflow_static_call__generic.make');
    final r = Dshflow_static_call__generic(n);
    return r;
  }
}

void flow_static_call__generic() {
  p('fixture.dart:48:6 flow_static_call__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:55:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__generic b = .make(a);
  return b.n;
}

class Dshflow_static_call__file {
  final int n;
  Dshflow_static_call__file(this.n);
  static Dshflow_static_call__file make(int n) {
    p('fixture.dart:67:36 Dshflow_static_call__file.make');
    final r = Dshflow_static_call__file(n);
    return r;
  }
}

void flow_static_call__file() {
  p('fixture.dart:74:6 flow_static_call__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_static_call__pkg() {
  p('fixture.dart:81:6 flow_static_call__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Dshflow_static_call__closure {
  final int n;
  Dshflow_static_call__closure(this.n);
  static Dshflow_static_call__closure make(int n) {
    p('fixture.dart:91:39 Dshflow_static_call__closure.make');
    final r = Dshflow_static_call__closure(n);
    return r;
  }
}

void flow_static_call__closure() {
  p('fixture.dart:98:6 flow_static_call__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:101:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__closure b = .make(a);
    return b.n;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Dshflow_static_call__iface {
  final int n;
  Dshflow_static_call__iface(this.n);
  static Dshflow_static_call__iface make(int n) {
    p('fixture.dart:115:37 Dshflow_static_call__iface.make');
    final r = Dshflow_static_call__iface(n);
    return r;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:127:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__iface b = .make(a);
    return b.n;
  }
}

void flow_static_call__iface() {
  p('fixture.dart:136:6 flow_static_call__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Dshflow_static_call__field {
  final int n;
  Dshflow_static_call__field(this.n);
  static Dshflow_static_call__field make(int n) {
    p('fixture.dart:147:37 Dshflow_static_call__field.make');
    final r = Dshflow_static_call__field(n);
    return r;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:157:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__field b = .make(a);
    this.f = b.n;
  }
}

void flow_static_call__field() {
  p('fixture.dart:166:6 flow_static_call__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Dshflow_static_call__elem {
  final int n;
  Dshflow_static_call__elem(this.n);
  static Dshflow_static_call__elem make(int n) {
    p('fixture.dart:178:36 Dshflow_static_call__elem.make');
    final r = Dshflow_static_call__elem(n);
    return r;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:185:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__elem b = .make(a);
  return <int>[b.n];
}

void flow_static_call__elem() {
  p('fixture.dart:193:6 flow_static_call__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
  static Dshctrl_1__call make(int n) {
    p('fixture.dart:204:26 Dshctrl_1__call.make');
    final r = Dshctrl_1__call(n);
    return r;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:211:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__call b = .make(a);
  return b.n;
}

void ctrl_1__call() {
  p('fixture.dart:219:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
  static Dshctrl_1__generic make(int n) {
    p('fixture.dart:229:29 Dshctrl_1__generic.make');
    final r = Dshctrl_1__generic(n);
    return r;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:236:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:243:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__generic b = .make(a);
  return b.n;
}

class Dshctrl_1__file {
  final int n;
  Dshctrl_1__file(this.n);
  static Dshctrl_1__file make(int n) {
    p('fixture.dart:255:26 Dshctrl_1__file.make');
    final r = Dshctrl_1__file(n);
    return r;
  }
}

void ctrl_1__file() {
  p('fixture.dart:262:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:269:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
  static Dshctrl_1__closure make(int n) {
    p('fixture.dart:279:29 Dshctrl_1__closure.make');
    final r = Dshctrl_1__closure(n);
    return r;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:286:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:289:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__closure b = .make(a);
    return b.n;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
  static Dshctrl_1__iface make(int n) {
    p('fixture.dart:303:27 Dshctrl_1__iface.make');
    final r = Dshctrl_1__iface(n);
    return r;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:315:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__iface b = .make(a);
    return b.n;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:324:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
  static Dshctrl_1__field make(int n) {
    p('fixture.dart:335:27 Dshctrl_1__field.make');
    final r = Dshctrl_1__field(n);
    return r;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:345:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__field b = .make(a);
    this.f = b.n;
  }
}

void ctrl_1__field() {
  p('fixture.dart:354:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
  static Dshctrl_1__elem make(int n) {
    p('fixture.dart:366:26 Dshctrl_1__elem.make');
    final r = Dshctrl_1__elem(n);
    return r;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:373:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__elem b = .make(a);
  return <int>[b.n];
}

void ctrl_1__elem() {
  p('fixture.dart:381:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Dshflow_static_call__mixin {
  final int n;
  Dshflow_static_call__mixin(this.n);
  static Dshflow_static_call__mixin make(int n) {
    p('fixture.dart:392:37 Dshflow_static_call__mixin.make');
    final r = Dshflow_static_call__mixin(n);
    return r;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:400:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__mixin b = .make(a);
    return b.n;
  }
}

class CtxHostE with CtxMixinE {}

void flow_static_call__mixin() {
  p('fixture.dart:411:6 flow_static_call__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Dshctrl_1__mixin {
  final int n;
  Dshctrl_1__mixin(this.n);
  static Dshctrl_1__mixin make(int n) {
    p('fixture.dart:422:27 Dshctrl_1__mixin.make');
    final r = Dshctrl_1__mixin(n);
    return r;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:430:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__mixin b = .make(a);
    return b.n;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:441:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__call': flow_static_call__call, 'flow_static_call__generic': flow_static_call__generic, 'flow_static_call__file': flow_static_call__file, 'flow_static_call__pkg': flow_static_call__pkg, 'flow_static_call__closure': flow_static_call__closure, 'flow_static_call__iface': flow_static_call__iface, 'flow_static_call__field': flow_static_call__field, 'flow_static_call__elem': flow_static_call__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_static_call__mixin': flow_static_call__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
