import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rcflow_redirect_arg_field__call {
  final int b;

  Rcflow_redirect_arg_field__call(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__call.named(int y) : b = y {
    p('fixture.dart:19:35 Rcflow_redirect_arg_field__call.named');
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:24:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__call(a).b;
  return r;
}

void flow_redirect_arg_field__call() {
  p('fixture.dart:32:6 flow_redirect_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Rcflow_redirect_arg_field__generic {
  final int b;

  Rcflow_redirect_arg_field__generic(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__generic.named(int y) : b = y {
    p('fixture.dart:45:38 Rcflow_redirect_arg_field__generic.named');
  }
}

void flow_redirect_arg_field__generic() {
  p('fixture.dart:50:6 flow_redirect_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:57:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__generic(a).b;
  return r;
}

class Rcflow_redirect_arg_field__file {
  final int b;

  Rcflow_redirect_arg_field__file(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__file.named(int y) : b = y {
    p('fixture.dart:72:35 Rcflow_redirect_arg_field__file.named');
  }
}

void flow_redirect_arg_field__file() {
  p('fixture.dart:77:6 flow_redirect_arg_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_redirect_arg_field__pkg() {
  p('fixture.dart:84:6 flow_redirect_arg_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Rcflow_redirect_arg_field__closure {
  final int b;

  Rcflow_redirect_arg_field__closure(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__closure.named(int y) : b = y {
    p('fixture.dart:97:38 Rcflow_redirect_arg_field__closure.named');
  }
}

void flow_redirect_arg_field__closure() {
  p('fixture.dart:102:6 flow_redirect_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:105:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__closure(a).b;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Rcflow_redirect_arg_field__iface {
  final int b;

  Rcflow_redirect_arg_field__iface(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__iface.named(int y) : b = y {
    p('fixture.dart:122:36 Rcflow_redirect_arg_field__iface.named');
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
    final r = Rcflow_redirect_arg_field__iface(a).b;
    return r;
  }
}

void flow_redirect_arg_field__iface() {
  p('fixture.dart:141:6 flow_redirect_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Rcflow_redirect_arg_field__field {
  final int b;

  Rcflow_redirect_arg_field__field(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__field.named(int y) : b = y {
    p('fixture.dart:155:36 Rcflow_redirect_arg_field__field.named');
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:163:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__field(a).b;
    this.f = r;
  }
}

void flow_redirect_arg_field__field() {
  p('fixture.dart:172:6 flow_redirect_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Rcflow_redirect_arg_field__elem {
  final int b;

  Rcflow_redirect_arg_field__elem(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__elem.named(int y) : b = y {
    p('fixture.dart:187:35 Rcflow_redirect_arg_field__elem.named');
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:192:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__elem(a).b;
  return <int>[r];
}

void flow_redirect_arg_field__elem() {
  p('fixture.dart:200:6 flow_redirect_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Rcctrl_1__call {
  final int b;

  Rcctrl_1__call(int v)
      : this.named(v);

  Rcctrl_1__call.named(int y) : b = y {
    p('fixture.dart:214:18 Rcctrl_1__call.named');
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:219:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__call(a).b;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:227:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Rcctrl_1__generic {
  final int b;

  Rcctrl_1__generic(int v)
      : this.named(v);

  Rcctrl_1__generic.named(int y) : b = y {
    p('fixture.dart:240:21 Rcctrl_1__generic.named');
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
  final r = Rcctrl_1__generic(a).b;
  return r;
}

class Rcctrl_1__file {
  final int b;

  Rcctrl_1__file(int v)
      : this.named(v);

  Rcctrl_1__file.named(int y) : b = y {
    p('fixture.dart:267:18 Rcctrl_1__file.named');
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

class Rcctrl_1__closure {
  final int b;

  Rcctrl_1__closure(int v)
      : this.named(v);

  Rcctrl_1__closure.named(int y) : b = y {
    p('fixture.dart:292:21 Rcctrl_1__closure.named');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:297:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:300:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Rcctrl_1__closure(a).b;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Rcctrl_1__iface {
  final int b;

  Rcctrl_1__iface(int v)
      : this.named(v);

  Rcctrl_1__iface.named(int y) : b = y {
    p('fixture.dart:317:19 Rcctrl_1__iface.named');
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
    final r = Rcctrl_1__iface(a).b;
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

class Rcctrl_1__field {
  final int b;

  Rcctrl_1__field(int v)
      : this.named(v);

  Rcctrl_1__field.named(int y) : b = y {
    p('fixture.dart:350:19 Rcctrl_1__field.named');
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:358:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rcctrl_1__field(a).b;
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

class Rcctrl_1__elem {
  final int b;

  Rcctrl_1__elem(int v)
      : this.named(v);

  Rcctrl_1__elem.named(int y) : b = y {
    p('fixture.dart:382:18 Rcctrl_1__elem.named');
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:387:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__elem(a).b;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:395:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Rcflow_redirect_arg_field__mixin {
  final int b;

  Rcflow_redirect_arg_field__mixin(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__mixin.named(int y) : b = y {
    p('fixture.dart:409:36 Rcflow_redirect_arg_field__mixin.named');
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:415:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__mixin(a).b;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_redirect_arg_field__mixin() {
  p('fixture.dart:426:6 flow_redirect_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Rcctrl_1__mixin {
  final int b;

  Rcctrl_1__mixin(int v)
      : this.named(v);

  Rcctrl_1__mixin.named(int y) : b = y {
    p('fixture.dart:440:19 Rcctrl_1__mixin.named');
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:446:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rcctrl_1__mixin(a).b;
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

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__call': flow_redirect_arg_field__call, 'flow_redirect_arg_field__generic': flow_redirect_arg_field__generic, 'flow_redirect_arg_field__file': flow_redirect_arg_field__file, 'flow_redirect_arg_field__pkg': flow_redirect_arg_field__pkg, 'flow_redirect_arg_field__closure': flow_redirect_arg_field__closure, 'flow_redirect_arg_field__iface': flow_redirect_arg_field__iface, 'flow_redirect_arg_field__field': flow_redirect_arg_field__field, 'flow_redirect_arg_field__elem': flow_redirect_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_redirect_arg_field__mixin': flow_redirect_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
