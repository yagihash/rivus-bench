import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_implicit_arg_field__call {
  final int n;
  Bxflow_implicit_arg_field__call(this.n);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__call(a).n;
  sink(r);
}

void flow_implicit_arg_field__call() {
  p('fixture.dart:23:6 flow_implicit_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bxflow_implicit_arg_field__generic {
  final int n;
  Bxflow_implicit_arg_field__generic(this.n);
}

void flow_implicit_arg_field__generic() {
  p('fixture.dart:34:6 flow_implicit_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__generic(a).n;
  sink(r);
}

class Bxflow_implicit_arg_field__closure {
  final int n;
  Bxflow_implicit_arg_field__closure(this.n);
}

void flow_implicit_arg_field__closure() {
  p('fixture.dart:54:6 flow_implicit_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Bxflow_implicit_arg_field__iface {
  final int n;
  Bxflow_implicit_arg_field__iface(this.n);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:77:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Bxflow_implicit_arg_field__iface(a).n;
    sink(r);
  }
}

void flow_implicit_arg_field__iface() {
  p('fixture.dart:86:6 flow_implicit_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bxflow_implicit_arg_field__field {
  final int n;
  Bxflow_implicit_arg_field__field(this.n);
}

class CtxBoxE {
  int f = 0;
}

void flow_implicit_arg_field__field() {
  p('fixture.dart:102:6 flow_implicit_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__field(a).n;
  sink(r);
}

class Bxflow_implicit_arg_field__elem {
  final int n;
  Bxflow_implicit_arg_field__elem(this.n);
}

void flow_implicit_arg_field__elem() {
  p('fixture.dart:119:6 flow_implicit_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__elem(a).n;
  sink(r);
}

class Bxctrl_1__call {
  final int n;
  Bxctrl_1__call(this.n);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:135:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__call(a).n;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bxctrl_1__generic {
  final int n;
  Bxctrl_1__generic(this.n);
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
  final r = Bxctrl_1__generic(a).n;
  sink(r);
}

class Bxctrl_1__closure {
  final int n;
  Bxctrl_1__closure(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:174:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:177:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__closure(a).n;
    sink(r);
  };
  ctxCl();
}

class Bxctrl_1__iface {
  final int n;
  Bxctrl_1__iface(this.n);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Bxctrl_1__iface(a).n;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:206:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bxctrl_1__field {
  final int n;
  Bxctrl_1__field(this.n);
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
  final r = Bxctrl_1__field(a).n;
  sink(r);
}

class Bxctrl_1__elem {
  final int n;
  Bxctrl_1__elem(this.n);
}

void ctrl_1__elem() {
  p('fixture.dart:239:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__elem(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_arg_field__call': flow_implicit_arg_field__call, 'flow_implicit_arg_field__generic': flow_implicit_arg_field__generic, 'flow_implicit_arg_field__closure': flow_implicit_arg_field__closure, 'flow_implicit_arg_field__iface': flow_implicit_arg_field__iface, 'flow_implicit_arg_field__field': flow_implicit_arg_field__field, 'flow_implicit_arg_field__elem': flow_implicit_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
