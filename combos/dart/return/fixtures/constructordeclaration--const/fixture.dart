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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:24:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__call(a).sum;
  return r;
}

void flow_const_arg_getter__call() {
  p('fixture.dart:32:6 flow_const_arg_getter__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Kflow_const_arg_getter__generic {
  final int a;
  final int b;
  const Kflow_const_arg_getter__generic(this.a) : b = 0;

  int get sum {
    p('fixture.dart:44:11 Kflow_const_arg_getter__generic.sum');
    return a + b;
  }
}

void flow_const_arg_getter__generic() {
  p('fixture.dart:50:6 flow_const_arg_getter__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:57:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__generic(a).sum;
  return r;
}

class Kflow_const_arg_getter__file {
  final int a;
  final int b;
  const Kflow_const_arg_getter__file(this.a) : b = 0;

  int get sum {
    p('fixture.dart:71:11 Kflow_const_arg_getter__file.sum');
    return a + b;
  }
}

void flow_const_arg_getter__file() {
  p('fixture.dart:77:6 flow_const_arg_getter__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_const_arg_getter__pkg() {
  p('fixture.dart:84:6 flow_const_arg_getter__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Kflow_const_arg_getter__closure {
  final int a;
  final int b;
  const Kflow_const_arg_getter__closure(this.a) : b = 0;

  int get sum {
    p('fixture.dart:96:11 Kflow_const_arg_getter__closure.sum');
    return a + b;
  }
}

void flow_const_arg_getter__closure() {
  p('fixture.dart:102:6 flow_const_arg_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:105:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__closure(a).sum;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Kflow_const_arg_getter__iface {
  final int a;
  final int b;
  const Kflow_const_arg_getter__iface(this.a) : b = 0;

  int get sum {
    p('fixture.dart:121:11 Kflow_const_arg_getter__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:132:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__iface(a).sum;
    return r;
  }
}

void flow_const_arg_getter__iface() {
  p('fixture.dart:141:6 flow_const_arg_getter__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Kflow_const_arg_getter__field {
  final int a;
  final int b;
  const Kflow_const_arg_getter__field(this.a) : b = 0;

  int get sum {
    p('fixture.dart:154:11 Kflow_const_arg_getter__field.sum');
    return a + b;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:163:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__field(a).sum;
    this.f = r;
  }
}

void flow_const_arg_getter__field() {
  p('fixture.dart:172:6 flow_const_arg_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Kflow_const_arg_getter__elem {
  final int a;
  final int b;
  const Kflow_const_arg_getter__elem(this.a) : b = 0;

  int get sum {
    p('fixture.dart:186:11 Kflow_const_arg_getter__elem.sum');
    return a + b;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:192:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__elem(a).sum;
  return <int>[r];
}

void flow_const_arg_getter__elem() {
  p('fixture.dart:200:6 flow_const_arg_getter__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Kctrl_1__call {
  final int a;
  final int b;
  const Kctrl_1__call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:213:11 Kctrl_1__call.sum');
    return a + b;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:219:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__call(a).sum;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:227:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Kctrl_1__generic {
  final int a;
  final int b;
  const Kctrl_1__generic(this.a) : b = 0;

  int get sum {
    p('fixture.dart:239:11 Kctrl_1__generic.sum');
    return a + b;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:245:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:252:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__generic(a).sum;
  return r;
}

class Kctrl_1__file {
  final int a;
  final int b;
  const Kctrl_1__file(this.a) : b = 0;

  int get sum {
    p('fixture.dart:266:11 Kctrl_1__file.sum');
    return a + b;
  }
}

void ctrl_1__file() {
  p('fixture.dart:272:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:279:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Kctrl_1__closure {
  final int a;
  final int b;
  const Kctrl_1__closure(this.a) : b = 0;

  int get sum {
    p('fixture.dart:291:11 Kctrl_1__closure.sum');
    return a + b;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:297:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:300:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__closure(a).sum;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Kctrl_1__iface {
  final int a;
  final int b;
  const Kctrl_1__iface(this.a) : b = 0;

  int get sum {
    p('fixture.dart:316:11 Kctrl_1__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:327:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__iface(a).sum;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:336:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Kctrl_1__field {
  final int a;
  final int b;
  const Kctrl_1__field(this.a) : b = 0;

  int get sum {
    p('fixture.dart:349:11 Kctrl_1__field.sum');
    return a + b;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:358:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__field(a).sum;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:367:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Kctrl_1__elem {
  final int a;
  final int b;
  const Kctrl_1__elem(this.a) : b = 0;

  int get sum {
    p('fixture.dart:381:11 Kctrl_1__elem.sum');
    return a + b;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:387:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__elem(a).sum;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:395:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Kflow_const_arg_getter__mixin {
  final int a;
  final int b;
  const Kflow_const_arg_getter__mixin(this.a) : b = 0;

  int get sum {
    p('fixture.dart:408:11 Kflow_const_arg_getter__mixin.sum');
    return a + b;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:415:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__mixin(a).sum;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_const_arg_getter__mixin() {
  p('fixture.dart:426:6 flow_const_arg_getter__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Kctrl_1__mixin {
  final int a;
  final int b;
  const Kctrl_1__mixin(this.a) : b = 0;

  int get sum {
    p('fixture.dart:439:11 Kctrl_1__mixin.sum');
    return a + b;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:446:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__mixin(a).sum;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:457:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter__call': flow_const_arg_getter__call, 'flow_const_arg_getter__generic': flow_const_arg_getter__generic, 'flow_const_arg_getter__file': flow_const_arg_getter__file, 'flow_const_arg_getter__pkg': flow_const_arg_getter__pkg, 'flow_const_arg_getter__closure': flow_const_arg_getter__closure, 'flow_const_arg_getter__iface': flow_const_arg_getter__iface, 'flow_const_arg_getter__field': flow_const_arg_getter__field, 'flow_const_arg_getter__elem': flow_const_arg_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_const_arg_getter__mixin': flow_const_arg_getter__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
