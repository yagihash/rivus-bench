import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_new_arg_field__call {
  final int n;
  Dshflow_new_arg_field__call(this.n);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__call b = .new(a);
  sink(b.n);
}

void flow_new_arg_field__call() {
  p('fixture.dart:23:6 flow_new_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Dshflow_new_arg_field__generic {
  final int n;
  Dshflow_new_arg_field__generic(this.n);
}

void flow_new_arg_field__generic() {
  p('fixture.dart:34:6 flow_new_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__generic b = .new(a);
  sink(b.n);
}

class Dshflow_new_arg_field__closure {
  final int n;
  Dshflow_new_arg_field__closure(this.n);
}

void flow_new_arg_field__closure() {
  p('fixture.dart:54:6 flow_new_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_new_arg_field__closure b = .new(a);
    sink(b.n);
  };
  ctxCl();
}

class Dshflow_new_arg_field__iface {
  final int n;
  Dshflow_new_arg_field__iface(this.n);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:77:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_new_arg_field__iface b = .new(a);
    sink(b.n);
  }
}

void flow_new_arg_field__iface() {
  p('fixture.dart:86:6 flow_new_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Dshflow_new_arg_field__field {
  final int n;
  Dshflow_new_arg_field__field(this.n);
}

class CtxBoxE {
  int f = 0;
}

void flow_new_arg_field__field() {
  p('fixture.dart:102:6 flow_new_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__field b = .new(a);
  sink(b.n);
}

class Dshflow_new_arg_field__elem {
  final int n;
  Dshflow_new_arg_field__elem(this.n);
}

void flow_new_arg_field__elem() {
  p('fixture.dart:119:6 flow_new_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__elem b = .new(a);
  sink(b.n);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:135:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__call b = .new(a);
  sink(b.n);
}

void ctrl_1__call() {
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
}

void ctrl_1__generic() {
  p('fixture.dart:154:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:160:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__generic b = .new(a);
  sink(b.n);
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:174:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:177:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__closure b = .new(a);
    sink(b.n);
  };
  ctxCl();
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__iface b = .new(a);
    sink(b.n);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:206:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:222:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__field b = .new(a);
  sink(b.n);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
}

void ctrl_1__elem() {
  p('fixture.dart:239:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__elem b = .new(a);
  sink(b.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_new_arg_field__call': flow_new_arg_field__call, 'flow_new_arg_field__generic': flow_new_arg_field__generic, 'flow_new_arg_field__closure': flow_new_arg_field__closure, 'flow_new_arg_field__iface': flow_new_arg_field__iface, 'flow_new_arg_field__field': flow_new_arg_field__field, 'flow_new_arg_field__elem': flow_new_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
