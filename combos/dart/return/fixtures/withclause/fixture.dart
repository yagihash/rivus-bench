import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Wmflow_mixin_super_arg__call {
  int pass(int v) {
    p('fixture.dart:14:7 Wmflow_mixin_super_arg__call.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__call with Wmflow_mixin_super_arg__call {}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:22:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__call();
  final r = h.pass(a);
  return r;
}

void flow_mixin_super_arg__call() {
  p('fixture.dart:31:6 flow_mixin_super_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:39:7 Wmflow_mixin_super_arg__generic.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__generic with Wmflow_mixin_super_arg__generic {}

void flow_mixin_super_arg__generic() {
  p('fixture.dart:47:6 flow_mixin_super_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:54:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__generic();
  final r = h.pass(a);
  return r;
}

mixin Wmflow_mixin_super_arg__file {
  int pass(int v) {
    p('fixture.dart:65:7 Wmflow_mixin_super_arg__file.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__file with Wmflow_mixin_super_arg__file {}

void flow_mixin_super_arg__file() {
  p('fixture.dart:73:6 flow_mixin_super_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_mixin_super_arg__pkg() {
  p('fixture.dart:80:6 flow_mixin_super_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:88:7 Wmflow_mixin_super_arg__closure.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__closure with Wmflow_mixin_super_arg__closure {}

void flow_mixin_super_arg__closure() {
  p('fixture.dart:96:6 flow_mixin_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:99:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:112:7 Wmflow_mixin_super_arg__iface.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__iface with Wmflow_mixin_super_arg__iface {}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:125:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__iface();
    final r = h.pass(a);
    return r;
  }
}

void flow_mixin_super_arg__iface() {
  p('fixture.dart:135:6 flow_mixin_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

mixin Wmflow_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:144:7 Wmflow_mixin_super_arg__field.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__field with Wmflow_mixin_super_arg__field {}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:155:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void flow_mixin_super_arg__field() {
  p('fixture.dart:165:6 flow_mixin_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:175:7 Wmflow_mixin_super_arg__elem.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__elem with Wmflow_mixin_super_arg__elem {}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:183:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__elem();
  final r = h.pass(a);
  return <int>[r];
}

void flow_mixin_super_arg__elem() {
  p('fixture.dart:192:6 flow_mixin_super_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin Wmctrl_1__call {
  int pass(int v) {
    p('fixture.dart:201:7 Wmctrl_1__call.pass');
    return v;
  }
}

class Whctrl_1__call with Wmctrl_1__call {}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:209:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__call();
  final r = h.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:218:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

mixin Wmctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:226:7 Wmctrl_1__generic.pass');
    return v;
  }
}

class Whctrl_1__generic with Wmctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:234:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:241:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__generic();
  final r = h.pass(a);
  return r;
}

mixin Wmctrl_1__file {
  int pass(int v) {
    p('fixture.dart:252:7 Wmctrl_1__file.pass');
    return v;
  }
}

class Whctrl_1__file with Wmctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:260:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:267:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

mixin Wmctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:275:7 Wmctrl_1__closure.pass');
    return v;
  }
}

class Whctrl_1__closure with Wmctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:283:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:286:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

mixin Wmctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:299:7 Wmctrl_1__iface.pass');
    return v;
  }
}

class Whctrl_1__iface with Wmctrl_1__iface {}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:312:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__iface();
    final r = h.pass(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:322:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

mixin Wmctrl_1__field {
  int pass(int v) {
    p('fixture.dart:331:7 Wmctrl_1__field.pass');
    return v;
  }
}

class Whctrl_1__field with Wmctrl_1__field {}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:342:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:352:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

mixin Wmctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:362:7 Wmctrl_1__elem.pass');
    return v;
  }
}

class Whctrl_1__elem with Wmctrl_1__elem {}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:370:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__elem();
  final r = h.pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:379:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin Wmflow_mixin_super_arg__mixin {
  int pass(int v) {
    p('fixture.dart:388:7 Wmflow_mixin_super_arg__mixin.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__mixin with Wmflow_mixin_super_arg__mixin {}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:397:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__mixin();
    final r = h.pass(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_super_arg__mixin() {
  p('fixture.dart:409:6 flow_mixin_super_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin Wmctrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:418:7 Wmctrl_1__mixin.pass');
    return v;
  }
}

class Whctrl_1__mixin with Wmctrl_1__mixin {}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:427:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__mixin();
    final r = h.pass(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:439:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_super_arg__call': flow_mixin_super_arg__call, 'flow_mixin_super_arg__generic': flow_mixin_super_arg__generic, 'flow_mixin_super_arg__file': flow_mixin_super_arg__file, 'flow_mixin_super_arg__pkg': flow_mixin_super_arg__pkg, 'flow_mixin_super_arg__closure': flow_mixin_super_arg__closure, 'flow_mixin_super_arg__iface': flow_mixin_super_arg__iface, 'flow_mixin_super_arg__field': flow_mixin_super_arg__field, 'flow_mixin_super_arg__elem': flow_mixin_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_super_arg__mixin': flow_mixin_super_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
