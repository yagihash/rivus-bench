import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_field__call {
  final int n;
  Dshflow_static_field__call(this.n);
  static Dshflow_static_field__call last = Dshflow_static_field__call(0);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:16:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__call.last = Dshflow_static_field__call(a);
  final Dshflow_static_field__call b = .last;
  return b.n;
}

void flow_static_field__call() {
  p('fixture.dart:25:6 flow_static_field__call');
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
  p('fixture.dart:38:6 flow_static_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__generic.last = Dshflow_static_field__generic(a);
  final Dshflow_static_field__generic b = .last;
  return b.n;
}

class Dshflow_static_field__closure {
  final int n;
  Dshflow_static_field__closure(this.n);
  static Dshflow_static_field__closure last = Dshflow_static_field__closure(0);
}

void flow_static_field__closure() {
  p('fixture.dart:61:6 flow_static_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:64:17 func-lit');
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
    p('fixture.dart:87:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__iface.last = Dshflow_static_field__iface(a);
    final Dshflow_static_field__iface b = .last;
    return b.n;
  }
}

void flow_static_field__iface() {
  p('fixture.dart:97:6 flow_static_field__iface');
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
    p('fixture.dart:114:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__field.last = Dshflow_static_field__field(a);
    final Dshflow_static_field__field b = .last;
    this.f = b.n;
  }
}

void flow_static_field__field() {
  p('fixture.dart:124:6 flow_static_field__field');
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
  p('fixture.dart:139:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__elem.last = Dshflow_static_field__elem(a);
  final Dshflow_static_field__elem b = .last;
  return <int>[b.n];
}

void flow_static_field__elem() {
  p('fixture.dart:148:6 flow_static_field__elem');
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
  p('fixture.dart:162:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__call.last = Dshctrl_1__call(a);
  final Dshctrl_1__call b = .last;
  return b.n;
}

void ctrl_1__call() {
  p('fixture.dart:171:6 ctrl_1__call');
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
  p('fixture.dart:184:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:191:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__generic.last = Dshctrl_1__generic(a);
  final Dshctrl_1__generic b = .last;
  return b.n;
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
  static Dshctrl_1__closure last = Dshctrl_1__closure(0);
}

void ctrl_1__closure() {
  p('fixture.dart:207:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:210:17 func-lit');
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
    p('fixture.dart:233:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__iface.last = Dshctrl_1__iface(a);
    final Dshctrl_1__iface b = .last;
    return b.n;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:243:6 ctrl_1__iface');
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
    p('fixture.dart:260:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__field.last = Dshctrl_1__field(a);
    final Dshctrl_1__field b = .last;
    this.f = b.n;
  }
}

void ctrl_1__field() {
  p('fixture.dart:270:6 ctrl_1__field');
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
  p('fixture.dart:285:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__elem.last = Dshctrl_1__elem(a);
  final Dshctrl_1__elem b = .last;
  return <int>[b.n];
}

void ctrl_1__elem() {
  p('fixture.dart:294:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field__call': flow_static_field__call, 'flow_static_field__generic': flow_static_field__generic, 'flow_static_field__closure': flow_static_field__closure, 'flow_static_field__iface': flow_static_field__iface, 'flow_static_field__field': flow_static_field__field, 'flow_static_field__elem': flow_static_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
