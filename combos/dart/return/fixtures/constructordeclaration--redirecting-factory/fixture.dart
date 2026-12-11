import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dotflow_redirect_arg_field__call {
  final int n;

  factory Dotflow_redirect_arg_field__call(int n) = Dotflow_redirect_arg_field__call._;

  Dotflow_redirect_arg_field__call._(this.n);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__call(a).n;
  return r;
}

void flow_redirect_arg_field__call() {
  p('fixture.dart:29:6 flow_redirect_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Dotflow_redirect_arg_field__generic {
  final int n;

  factory Dotflow_redirect_arg_field__generic(int n) = Dotflow_redirect_arg_field__generic._;

  Dotflow_redirect_arg_field__generic._(this.n);
}

void flow_redirect_arg_field__generic() {
  p('fixture.dart:44:6 flow_redirect_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:51:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__generic(a).n;
  return r;
}

class Dotflow_redirect_arg_field__file {
  final int n;

  factory Dotflow_redirect_arg_field__file(int n) = Dotflow_redirect_arg_field__file._;

  Dotflow_redirect_arg_field__file._(this.n);
}

void flow_redirect_arg_field__file() {
  p('fixture.dart:68:6 flow_redirect_arg_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_redirect_arg_field__pkg() {
  p('fixture.dart:75:6 flow_redirect_arg_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Dotflow_redirect_arg_field__closure {
  final int n;

  factory Dotflow_redirect_arg_field__closure(int n) = Dotflow_redirect_arg_field__closure._;

  Dotflow_redirect_arg_field__closure._(this.n);
}

void flow_redirect_arg_field__closure() {
  p('fixture.dart:90:6 flow_redirect_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:93:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__closure(a).n;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Dotflow_redirect_arg_field__iface {
  final int n;

  factory Dotflow_redirect_arg_field__iface(int n) = Dotflow_redirect_arg_field__iface._;

  Dotflow_redirect_arg_field__iface._(this.n);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:117:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__iface(a).n;
    return r;
  }
}

void flow_redirect_arg_field__iface() {
  p('fixture.dart:126:6 flow_redirect_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Dotflow_redirect_arg_field__field {
  final int n;

  factory Dotflow_redirect_arg_field__field(int n) = Dotflow_redirect_arg_field__field._;

  Dotflow_redirect_arg_field__field._(this.n);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:145:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__field(a).n;
    this.f = r;
  }
}

void flow_redirect_arg_field__field() {
  p('fixture.dart:154:6 flow_redirect_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Dotflow_redirect_arg_field__elem {
  final int n;

  factory Dotflow_redirect_arg_field__elem(int n) = Dotflow_redirect_arg_field__elem._;

  Dotflow_redirect_arg_field__elem._(this.n);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:171:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__elem(a).n;
  return <int>[r];
}

void flow_redirect_arg_field__elem() {
  p('fixture.dart:179:6 flow_redirect_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Dotctrl_1__call {
  final int n;

  factory Dotctrl_1__call(int n) = Dotctrl_1__call._;

  Dotctrl_1__call._(this.n);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:195:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__call(a).n;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:203:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Dotctrl_1__generic {
  final int n;

  factory Dotctrl_1__generic(int n) = Dotctrl_1__generic._;

  Dotctrl_1__generic._(this.n);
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
  final r = Dotctrl_1__generic(a).n;
  return r;
}

class Dotctrl_1__file {
  final int n;

  factory Dotctrl_1__file(int n) = Dotctrl_1__file._;

  Dotctrl_1__file._(this.n);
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

class Dotctrl_1__closure {
  final int n;

  factory Dotctrl_1__closure(int n) = Dotctrl_1__closure._;

  Dotctrl_1__closure._(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:264:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:267:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__closure(a).n;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Dotctrl_1__iface {
  final int n;

  factory Dotctrl_1__iface(int n) = Dotctrl_1__iface._;

  Dotctrl_1__iface._(this.n);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:291:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__iface(a).n;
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

class Dotctrl_1__field {
  final int n;

  factory Dotctrl_1__field(int n) = Dotctrl_1__field._;

  Dotctrl_1__field._(this.n);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:319:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__field(a).n;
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

class Dotctrl_1__elem {
  final int n;

  factory Dotctrl_1__elem(int n) = Dotctrl_1__elem._;

  Dotctrl_1__elem._(this.n);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:345:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__elem(a).n;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:353:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Dotflow_redirect_arg_field__mixin {
  final int n;

  factory Dotflow_redirect_arg_field__mixin(int n) = Dotflow_redirect_arg_field__mixin._;

  Dotflow_redirect_arg_field__mixin._(this.n);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:370:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__mixin(a).n;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_redirect_arg_field__mixin() {
  p('fixture.dart:381:6 flow_redirect_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Dotctrl_1__mixin {
  final int n;

  factory Dotctrl_1__mixin(int n) = Dotctrl_1__mixin._;

  Dotctrl_1__mixin._(this.n);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:398:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__mixin(a).n;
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

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__call': flow_redirect_arg_field__call, 'flow_redirect_arg_field__generic': flow_redirect_arg_field__generic, 'flow_redirect_arg_field__file': flow_redirect_arg_field__file, 'flow_redirect_arg_field__pkg': flow_redirect_arg_field__pkg, 'flow_redirect_arg_field__closure': flow_redirect_arg_field__closure, 'flow_redirect_arg_field__iface': flow_redirect_arg_field__iface, 'flow_redirect_arg_field__field': flow_redirect_arg_field__field, 'flow_redirect_arg_field__elem': flow_redirect_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_redirect_arg_field__mixin': flow_redirect_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
