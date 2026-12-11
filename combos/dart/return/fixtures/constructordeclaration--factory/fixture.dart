import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Shapeflow_factory_arg_field__call {
  final int n;
  Shapeflow_factory_arg_field__call._(this.n);

  factory Shapeflow_factory_arg_field__call(int n) {
    p('fixture.dart:17:11 Shapeflow_factory_arg_field__call');
    return Shapeflow_factory_arg_field__call._(n);
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:23:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__call(a).n;
  return r;
}

void flow_factory_arg_field__call() {
  p('fixture.dart:31:6 flow_factory_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Shapeflow_factory_arg_field__generic {
  final int n;
  Shapeflow_factory_arg_field__generic._(this.n);

  factory Shapeflow_factory_arg_field__generic(int n) {
    p('fixture.dart:42:11 Shapeflow_factory_arg_field__generic');
    return Shapeflow_factory_arg_field__generic._(n);
  }
}

void flow_factory_arg_field__generic() {
  p('fixture.dart:48:6 flow_factory_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:55:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__generic(a).n;
  return r;
}

class Shapeflow_factory_arg_field__file {
  final int n;
  Shapeflow_factory_arg_field__file._(this.n);

  factory Shapeflow_factory_arg_field__file(int n) {
    p('fixture.dart:68:11 Shapeflow_factory_arg_field__file');
    return Shapeflow_factory_arg_field__file._(n);
  }
}

void flow_factory_arg_field__file() {
  p('fixture.dart:74:6 flow_factory_arg_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_factory_arg_field__pkg() {
  p('fixture.dart:81:6 flow_factory_arg_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Shapeflow_factory_arg_field__closure {
  final int n;
  Shapeflow_factory_arg_field__closure._(this.n);

  factory Shapeflow_factory_arg_field__closure(int n) {
    p('fixture.dart:92:11 Shapeflow_factory_arg_field__closure');
    return Shapeflow_factory_arg_field__closure._(n);
  }
}

void flow_factory_arg_field__closure() {
  p('fixture.dart:98:6 flow_factory_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:101:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__closure(a).n;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Shapeflow_factory_arg_field__iface {
  final int n;
  Shapeflow_factory_arg_field__iface._(this.n);

  factory Shapeflow_factory_arg_field__iface(int n) {
    p('fixture.dart:116:11 Shapeflow_factory_arg_field__iface');
    return Shapeflow_factory_arg_field__iface._(n);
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
    final r = Shapeflow_factory_arg_field__iface(a).n;
    return r;
  }
}

void flow_factory_arg_field__iface() {
  p('fixture.dart:136:6 flow_factory_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Shapeflow_factory_arg_field__field {
  final int n;
  Shapeflow_factory_arg_field__field._(this.n);

  factory Shapeflow_factory_arg_field__field(int n) {
    p('fixture.dart:148:11 Shapeflow_factory_arg_field__field');
    return Shapeflow_factory_arg_field__field._(n);
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:157:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__field(a).n;
    this.f = r;
  }
}

void flow_factory_arg_field__field() {
  p('fixture.dart:166:6 flow_factory_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Shapeflow_factory_arg_field__elem {
  final int n;
  Shapeflow_factory_arg_field__elem._(this.n);

  factory Shapeflow_factory_arg_field__elem(int n) {
    p('fixture.dart:179:11 Shapeflow_factory_arg_field__elem');
    return Shapeflow_factory_arg_field__elem._(n);
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:185:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__elem(a).n;
  return <int>[r];
}

void flow_factory_arg_field__elem() {
  p('fixture.dart:193:6 flow_factory_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Shapectrl_1__call {
  final int n;
  Shapectrl_1__call._(this.n);

  factory Shapectrl_1__call(int n) {
    p('fixture.dart:205:11 Shapectrl_1__call');
    return Shapectrl_1__call._(n);
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:211:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__call(a).n;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:219:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Shapectrl_1__generic {
  final int n;
  Shapectrl_1__generic._(this.n);

  factory Shapectrl_1__generic(int n) {
    p('fixture.dart:230:11 Shapectrl_1__generic');
    return Shapectrl_1__generic._(n);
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
  final r = Shapectrl_1__generic(a).n;
  return r;
}

class Shapectrl_1__file {
  final int n;
  Shapectrl_1__file._(this.n);

  factory Shapectrl_1__file(int n) {
    p('fixture.dart:256:11 Shapectrl_1__file');
    return Shapectrl_1__file._(n);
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

class Shapectrl_1__closure {
  final int n;
  Shapectrl_1__closure._(this.n);

  factory Shapectrl_1__closure(int n) {
    p('fixture.dart:280:11 Shapectrl_1__closure');
    return Shapectrl_1__closure._(n);
  }
}

void ctrl_1__closure() {
  p('fixture.dart:286:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:289:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__closure(a).n;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Shapectrl_1__iface {
  final int n;
  Shapectrl_1__iface._(this.n);

  factory Shapectrl_1__iface(int n) {
    p('fixture.dart:304:11 Shapectrl_1__iface');
    return Shapectrl_1__iface._(n);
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
    final r = Shapectrl_1__iface(a).n;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:324:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Shapectrl_1__field {
  final int n;
  Shapectrl_1__field._(this.n);

  factory Shapectrl_1__field(int n) {
    p('fixture.dart:336:11 Shapectrl_1__field');
    return Shapectrl_1__field._(n);
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:345:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__field(a).n;
    this.f = r;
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

class Shapectrl_1__elem {
  final int n;
  Shapectrl_1__elem._(this.n);

  factory Shapectrl_1__elem(int n) {
    p('fixture.dart:367:11 Shapectrl_1__elem');
    return Shapectrl_1__elem._(n);
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:373:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__elem(a).n;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:381:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Shapeflow_factory_arg_field__mixin {
  final int n;
  Shapeflow_factory_arg_field__mixin._(this.n);

  factory Shapeflow_factory_arg_field__mixin(int n) {
    p('fixture.dart:393:11 Shapeflow_factory_arg_field__mixin');
    return Shapeflow_factory_arg_field__mixin._(n);
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:400:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__mixin(a).n;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_factory_arg_field__mixin() {
  p('fixture.dart:411:6 flow_factory_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Shapectrl_1__mixin {
  final int n;
  Shapectrl_1__mixin._(this.n);

  factory Shapectrl_1__mixin(int n) {
    p('fixture.dart:423:11 Shapectrl_1__mixin');
    return Shapectrl_1__mixin._(n);
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:430:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__mixin(a).n;
    return r;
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

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field__call': flow_factory_arg_field__call, 'flow_factory_arg_field__generic': flow_factory_arg_field__generic, 'flow_factory_arg_field__file': flow_factory_arg_field__file, 'flow_factory_arg_field__pkg': flow_factory_arg_field__pkg, 'flow_factory_arg_field__closure': flow_factory_arg_field__closure, 'flow_factory_arg_field__iface': flow_factory_arg_field__iface, 'flow_factory_arg_field__field': flow_factory_arg_field__field, 'flow_factory_arg_field__elem': flow_factory_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_factory_arg_field__mixin': flow_factory_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
