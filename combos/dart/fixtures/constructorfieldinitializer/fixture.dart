import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fiflow_init_arg_field__call {
  final int b;
  Fiflow_init_arg_field__call(int v) : this.b = v;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__call(a).b;
  sink(r);
}

void flow_init_arg_field__call() {
  p('fixture.dart:23:6 flow_init_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fiflow_init_arg_field__generic {
  final int b;
  Fiflow_init_arg_field__generic(int v) : this.b = v;
}

void flow_init_arg_field__generic() {
  p('fixture.dart:34:6 flow_init_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__generic(a).b;
  sink(r);
}

class Fiflow_init_arg_field__closure {
  final int b;
  Fiflow_init_arg_field__closure(int v) : this.b = v;
}

void flow_init_arg_field__closure() {
  p('fixture.dart:54:6 flow_init_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__closure(a).b;
    sink(r);
  };
  ctxCl();
}

class Fiflow_init_arg_field__iface {
  final int b;
  Fiflow_init_arg_field__iface(int v) : this.b = v;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:77:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__iface(a).b;
    sink(r);
  }
}

void flow_init_arg_field__iface() {
  p('fixture.dart:86:6 flow_init_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fiflow_init_arg_field__field {
  final int b;
  Fiflow_init_arg_field__field(int v) : this.b = v;
}

class CtxBoxE {
  int f = 0;
}

void flow_init_arg_field__field() {
  p('fixture.dart:102:6 flow_init_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__field(a).b;
  sink(r);
}

class Fiflow_init_arg_field__elem {
  final int b;
  Fiflow_init_arg_field__elem(int v) : this.b = v;
}

void flow_init_arg_field__elem() {
  p('fixture.dart:119:6 flow_init_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__elem(a).b;
  sink(r);
}

class Fictrl_1__call {
  final int b;
  Fictrl_1__call(int v) : this.b = v;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:135:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__call(a).b;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fictrl_1__generic {
  final int b;
  Fictrl_1__generic(int v) : this.b = v;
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
  final r = Fictrl_1__generic(a).b;
  sink(r);
}

class Fictrl_1__closure {
  final int b;
  Fictrl_1__closure(int v) : this.b = v;
}

void ctrl_1__closure() {
  p('fixture.dart:174:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:177:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__closure(a).b;
    sink(r);
  };
  ctxCl();
}

class Fictrl_1__iface {
  final int b;
  Fictrl_1__iface(int v) : this.b = v;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__iface(a).b;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:206:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fictrl_1__field {
  final int b;
  Fictrl_1__field(int v) : this.b = v;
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
  final r = Fictrl_1__field(a).b;
  sink(r);
}

class Fictrl_1__elem {
  final int b;
  Fictrl_1__elem(int v) : this.b = v;
}

void ctrl_1__elem() {
  p('fixture.dart:239:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__elem(a).b;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field__call': flow_init_arg_field__call, 'flow_init_arg_field__generic': flow_init_arg_field__generic, 'flow_init_arg_field__closure': flow_init_arg_field__closure, 'flow_init_arg_field__iface': flow_init_arg_field__iface, 'flow_init_arg_field__field': flow_init_arg_field__field, 'flow_init_arg_field__elem': flow_init_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
