import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_field__call {
  final int n;
  Dshflow_static_field__call(this.n);
  static Dshflow_static_field__call last = Dshflow_static_field__call(0);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:19:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__call.last = Dshflow_static_field__call(a);
  final Dshflow_static_field__call b = .last;
  return b.n;
}

void flow_static_field__call() {
  p('fixture.dart:28:6 flow_static_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Dshflow_static_field__generic {
  final int n;
  Dshflow_static_field__generic(this.n);
  static Dshflow_static_field__generic last = Dshflow_static_field__generic(0);
}

void flow_static_field__generic() {
  p('fixture.dart:41:6 flow_static_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__generic.last = Dshflow_static_field__generic(a);
  final Dshflow_static_field__generic b = .last;
  return b.n;
}

class Dshflow_static_field__file {
  final int n;
  Dshflow_static_field__file(this.n);
  static Dshflow_static_field__file last = Dshflow_static_field__file(0);
}

void flow_static_field__file() {
  p('fixture.dart:64:6 flow_static_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_static_field__pkg() {
  p('fixture.dart:71:6 flow_static_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Dshflow_static_field__closure {
  final int n;
  Dshflow_static_field__closure(this.n);
  static Dshflow_static_field__closure last = Dshflow_static_field__closure(0);
}

void flow_static_field__closure() {
  p('fixture.dart:84:6 flow_static_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:87:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__closure.last = Dshflow_static_field__closure(a);
    final Dshflow_static_field__closure b = .last;
    return b.n;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Dshflow_static_field__iface {
  final int n;
  Dshflow_static_field__iface(this.n);
  static Dshflow_static_field__iface last = Dshflow_static_field__iface(0);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:110:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__iface.last = Dshflow_static_field__iface(a);
    final Dshflow_static_field__iface b = .last;
    return b.n;
  }
}

void flow_static_field__iface() {
  p('fixture.dart:120:6 flow_static_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Dshflow_static_field__field {
  final int n;
  Dshflow_static_field__field(this.n);
  static Dshflow_static_field__field last = Dshflow_static_field__field(0);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:137:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__field.last = Dshflow_static_field__field(a);
    final Dshflow_static_field__field b = .last;
    this.f = b.n;
  }
}

void flow_static_field__field() {
  p('fixture.dart:147:6 flow_static_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Dshflow_static_field__elem {
  final int n;
  Dshflow_static_field__elem(this.n);
  static Dshflow_static_field__elem last = Dshflow_static_field__elem(0);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:162:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__elem.last = Dshflow_static_field__elem(a);
  final Dshflow_static_field__elem b = .last;
  return <int>[b.n];
}

void flow_static_field__elem() {
  p('fixture.dart:171:6 flow_static_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
  static Dshctrl_1__call last = Dshctrl_1__call(0);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:185:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__call.last = Dshctrl_1__call(a);
  final Dshctrl_1__call b = .last;
  return b.n;
}

void ctrl_1__call() {
  p('fixture.dart:194:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
  static Dshctrl_1__generic last = Dshctrl_1__generic(0);
}

void ctrl_1__generic() {
  p('fixture.dart:207:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:214:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__generic.last = Dshctrl_1__generic(a);
  final Dshctrl_1__generic b = .last;
  return b.n;
}

class Dshctrl_1__file {
  final int n;
  Dshctrl_1__file(this.n);
  static Dshctrl_1__file last = Dshctrl_1__file(0);
}

void ctrl_1__file() {
  p('fixture.dart:230:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:237:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
  static Dshctrl_1__closure last = Dshctrl_1__closure(0);
}

void ctrl_1__closure() {
  p('fixture.dart:250:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:253:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__closure.last = Dshctrl_1__closure(a);
    final Dshctrl_1__closure b = .last;
    return b.n;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
  static Dshctrl_1__iface last = Dshctrl_1__iface(0);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:276:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__iface.last = Dshctrl_1__iface(a);
    final Dshctrl_1__iface b = .last;
    return b.n;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:286:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
  static Dshctrl_1__field last = Dshctrl_1__field(0);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:303:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__field.last = Dshctrl_1__field(a);
    final Dshctrl_1__field b = .last;
    this.f = b.n;
  }
}

void ctrl_1__field() {
  p('fixture.dart:313:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
  static Dshctrl_1__elem last = Dshctrl_1__elem(0);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:328:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__elem.last = Dshctrl_1__elem(a);
  final Dshctrl_1__elem b = .last;
  return <int>[b.n];
}

void ctrl_1__elem() {
  p('fixture.dart:337:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Dshflow_static_field__mixin {
  final int n;
  Dshflow_static_field__mixin(this.n);
  static Dshflow_static_field__mixin last = Dshflow_static_field__mixin(0);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:352:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__mixin.last = Dshflow_static_field__mixin(a);
    final Dshflow_static_field__mixin b = .last;
    return b.n;
  }
}

class CtxHostE with CtxMixinE {}

void flow_static_field__mixin() {
  p('fixture.dart:364:6 flow_static_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Dshctrl_1__mixin {
  final int n;
  Dshctrl_1__mixin(this.n);
  static Dshctrl_1__mixin last = Dshctrl_1__mixin(0);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:379:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__mixin.last = Dshctrl_1__mixin(a);
    final Dshctrl_1__mixin b = .last;
    return b.n;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:391:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field__call': flow_static_field__call, 'flow_static_field__generic': flow_static_field__generic, 'flow_static_field__file': flow_static_field__file, 'flow_static_field__pkg': flow_static_field__pkg, 'flow_static_field__closure': flow_static_field__closure, 'flow_static_field__iface': flow_static_field__iface, 'flow_static_field__field': flow_static_field__field, 'flow_static_field__elem': flow_static_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_static_field__mixin': flow_static_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
