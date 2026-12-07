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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:16:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__call.last = Dshflow_static_field__call(a);
  final Dshflow_static_field__call b = .last;
  sink(b.n);
}

void flow_static_field__call() {
  p('fixture.dart:25:6 flow_static_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Dshflow_static_field__generic {
  final int n;
  Dshflow_static_field__generic(this.n);
  static Dshflow_static_field__generic last = Dshflow_static_field__generic(0);
}

void flow_static_field__generic() {
  p('fixture.dart:37:6 flow_static_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__generic.last = Dshflow_static_field__generic(a);
  final Dshflow_static_field__generic b = .last;
  sink(b.n);
}

class Dshflow_static_field__closure {
  final int n;
  Dshflow_static_field__closure(this.n);
  static Dshflow_static_field__closure last = Dshflow_static_field__closure(0);
}

void flow_static_field__closure() {
  p('fixture.dart:59:6 flow_static_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:62:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__closure.last = Dshflow_static_field__closure(a);
    final Dshflow_static_field__closure b = .last;
    sink(b.n);
  };
  ctxCl();
}

class Dshflow_static_field__iface {
  final int n;
  Dshflow_static_field__iface(this.n);
  static Dshflow_static_field__iface last = Dshflow_static_field__iface(0);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:84:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    Dshflow_static_field__iface.last = Dshflow_static_field__iface(a);
    final Dshflow_static_field__iface b = .last;
    sink(b.n);
  }
}

void flow_static_field__iface() {
  p('fixture.dart:94:6 flow_static_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Dshflow_static_field__field {
  final int n;
  Dshflow_static_field__field(this.n);
  static Dshflow_static_field__field last = Dshflow_static_field__field(0);
}

class CtxBoxE {
  int f = 0;
}

void flow_static_field__field() {
  p('fixture.dart:111:6 flow_static_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__field.last = Dshflow_static_field__field(a);
  final Dshflow_static_field__field b = .last;
  sink(b.n);
}

class Dshflow_static_field__elem {
  final int n;
  Dshflow_static_field__elem(this.n);
  static Dshflow_static_field__elem last = Dshflow_static_field__elem(0);
}

void flow_static_field__elem() {
  p('fixture.dart:130:6 flow_static_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__elem.last = Dshflow_static_field__elem(a);
  final Dshflow_static_field__elem b = .last;
  sink(b.n);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
  static Dshctrl_1__call last = Dshctrl_1__call(0);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:148:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__call.last = Dshctrl_1__call(a);
  final Dshctrl_1__call b = .last;
  sink(b.n);
}

void ctrl_1__call() {
  p('fixture.dart:157:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
  static Dshctrl_1__generic last = Dshctrl_1__generic(0);
}

void ctrl_1__generic() {
  p('fixture.dart:169:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:175:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__generic.last = Dshctrl_1__generic(a);
  final Dshctrl_1__generic b = .last;
  sink(b.n);
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
  static Dshctrl_1__closure last = Dshctrl_1__closure(0);
}

void ctrl_1__closure() {
  p('fixture.dart:191:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:194:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__closure.last = Dshctrl_1__closure(a);
    final Dshctrl_1__closure b = .last;
    sink(b.n);
  };
  ctxCl();
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
  static Dshctrl_1__iface last = Dshctrl_1__iface(0);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:216:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    Dshctrl_1__iface.last = Dshctrl_1__iface(a);
    final Dshctrl_1__iface b = .last;
    sink(b.n);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:226:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
  static Dshctrl_1__field last = Dshctrl_1__field(0);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:243:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__field.last = Dshctrl_1__field(a);
  final Dshctrl_1__field b = .last;
  sink(b.n);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
  static Dshctrl_1__elem last = Dshctrl_1__elem(0);
}

void ctrl_1__elem() {
  p('fixture.dart:262:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__elem.last = Dshctrl_1__elem(a);
  final Dshctrl_1__elem b = .last;
  sink(b.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_field__call': flow_static_field__call, 'flow_static_field__generic': flow_static_field__generic, 'flow_static_field__closure': flow_static_field__closure, 'flow_static_field__iface': flow_static_field__iface, 'flow_static_field__field': flow_static_field__field, 'flow_static_field__elem': flow_static_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
