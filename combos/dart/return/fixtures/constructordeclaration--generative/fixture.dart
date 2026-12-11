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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__call(a).w;
  return r;
}

void flow_generative_arg_field__call() {
  p('fixture.dart:29:6 flow_generative_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Ptflow_generative_arg_field__generic {
  final int w;

  Ptflow_generative_arg_field__generic(int v) : w = v {
    p('fixture.dart:39:3 Ptflow_generative_arg_field__generic');
  }
}

void flow_generative_arg_field__generic() {
  p('fixture.dart:44:6 flow_generative_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:51:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__generic(a).w;
  return r;
}

class Ptflow_generative_arg_field__file {
  final int w;

  Ptflow_generative_arg_field__file(int v) : w = v {
    p('fixture.dart:63:3 Ptflow_generative_arg_field__file');
  }
}

void flow_generative_arg_field__file() {
  p('fixture.dart:68:6 flow_generative_arg_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_generative_arg_field__pkg() {
  p('fixture.dart:75:6 flow_generative_arg_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Ptflow_generative_arg_field__closure {
  final int w;

  Ptflow_generative_arg_field__closure(int v) : w = v {
    p('fixture.dart:85:3 Ptflow_generative_arg_field__closure');
  }
}

void flow_generative_arg_field__closure() {
  p('fixture.dart:90:6 flow_generative_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:93:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__closure(a).w;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ptflow_generative_arg_field__iface {
  final int w;

  Ptflow_generative_arg_field__iface(int v) : w = v {
    p('fixture.dart:107:3 Ptflow_generative_arg_field__iface');
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:117:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__iface(a).w;
    return r;
  }
}

void flow_generative_arg_field__iface() {
  p('fixture.dart:126:6 flow_generative_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ptflow_generative_arg_field__field {
  final int w;

  Ptflow_generative_arg_field__field(int v) : w = v {
    p('fixture.dart:137:3 Ptflow_generative_arg_field__field');
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:145:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__field(a).w;
    this.f = r;
  }
}

void flow_generative_arg_field__field() {
  p('fixture.dart:154:6 flow_generative_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ptflow_generative_arg_field__elem {
  final int w;

  Ptflow_generative_arg_field__elem(int v) : w = v {
    p('fixture.dart:166:3 Ptflow_generative_arg_field__elem');
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:171:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__elem(a).w;
  return <int>[r];
}

void flow_generative_arg_field__elem() {
  p('fixture.dart:179:6 flow_generative_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Ptctrl_1__call {
  final int w;

  Ptctrl_1__call(int v) : w = v {
    p('fixture.dart:190:3 Ptctrl_1__call');
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:195:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__call(a).w;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:203:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Ptctrl_1__generic {
  final int w;

  Ptctrl_1__generic(int v) : w = v {
    p('fixture.dart:213:3 Ptctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:218:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:225:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__generic(a).w;
  return r;
}

class Ptctrl_1__file {
  final int w;

  Ptctrl_1__file(int v) : w = v {
    p('fixture.dart:237:3 Ptctrl_1__file');
  }
}

void ctrl_1__file() {
  p('fixture.dart:242:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:249:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Ptctrl_1__closure {
  final int w;

  Ptctrl_1__closure(int v) : w = v {
    p('fixture.dart:259:3 Ptctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:264:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:267:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__closure(a).w;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ptctrl_1__iface {
  final int w;

  Ptctrl_1__iface(int v) : w = v {
    p('fixture.dart:281:3 Ptctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:291:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__iface(a).w;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:300:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ptctrl_1__field {
  final int w;

  Ptctrl_1__field(int v) : w = v {
    p('fixture.dart:311:3 Ptctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:319:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__field(a).w;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:328:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ptctrl_1__elem {
  final int w;

  Ptctrl_1__elem(int v) : w = v {
    p('fixture.dart:340:3 Ptctrl_1__elem');
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:345:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__elem(a).w;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:353:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Ptflow_generative_arg_field__mixin {
  final int w;

  Ptflow_generative_arg_field__mixin(int v) : w = v {
    p('fixture.dart:364:3 Ptflow_generative_arg_field__mixin');
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:370:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__mixin(a).w;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_generative_arg_field__mixin() {
  p('fixture.dart:381:6 flow_generative_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Ptctrl_1__mixin {
  final int w;

  Ptctrl_1__mixin(int v) : w = v {
    p('fixture.dart:392:3 Ptctrl_1__mixin');
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:398:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__mixin(a).w;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:409:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field__call': flow_generative_arg_field__call, 'flow_generative_arg_field__generic': flow_generative_arg_field__generic, 'flow_generative_arg_field__file': flow_generative_arg_field__file, 'flow_generative_arg_field__pkg': flow_generative_arg_field__pkg, 'flow_generative_arg_field__closure': flow_generative_arg_field__closure, 'flow_generative_arg_field__iface': flow_generative_arg_field__iface, 'flow_generative_arg_field__field': flow_generative_arg_field__field, 'flow_generative_arg_field__elem': flow_generative_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_generative_arg_field__mixin': flow_generative_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
