import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_named_arg_field__call<T> {
  final T a;
  Pairflow_named_arg_field__call.of(this.a);
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:15:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__call<int>.of(a).a;
  sink(r);
}

void flow_named_arg_field__call() {
  p('fixture.dart:23:6 flow_named_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Pairflow_named_arg_field__generic<T> {
  final T a;
  Pairflow_named_arg_field__generic.of(this.a);
}

void flow_named_arg_field__generic() {
  p('fixture.dart:34:6 flow_named_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__generic<int>.of(a).a;
  sink(r);
}

class Pairflow_named_arg_field__closure<T> {
  final T a;
  Pairflow_named_arg_field__closure.of(this.a);
}

void flow_named_arg_field__closure() {
  p('fixture.dart:54:6 flow_named_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:57:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = new Pairflow_named_arg_field__closure<int>.of(a).a;
    sink(r);
  };
  ctxCl();
}

class Pairflow_named_arg_field__iface<T> {
  final T a;
  Pairflow_named_arg_field__iface.of(this.a);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:77:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = new Pairflow_named_arg_field__iface<int>.of(a).a;
    sink(r);
  }
}

void flow_named_arg_field__iface() {
  p('fixture.dart:86:6 flow_named_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Pairflow_named_arg_field__field<T> {
  final T a;
  Pairflow_named_arg_field__field.of(this.a);
}

class CtxBoxE {
  int f = 0;
}

void flow_named_arg_field__field() {
  p('fixture.dart:102:6 flow_named_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__field<int>.of(a).a;
  sink(r);
}

class Pairflow_named_arg_field__elem<T> {
  final T a;
  Pairflow_named_arg_field__elem.of(this.a);
}

void flow_named_arg_field__elem() {
  p('fixture.dart:119:6 flow_named_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__elem<int>.of(a).a;
  sink(r);
}

class Pairctrl_1__call<T> {
  final T a;
  Pairctrl_1__call.of(this.a);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:135:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__call<int>.of(a).a;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Pairctrl_1__generic<T> {
  final T a;
  Pairctrl_1__generic.of(this.a);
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
  final r = new Pairctrl_1__generic<int>.of(a).a;
  sink(r);
}

class Pairctrl_1__closure<T> {
  final T a;
  Pairctrl_1__closure.of(this.a);
}

void ctrl_1__closure() {
  p('fixture.dart:174:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:177:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = new Pairctrl_1__closure<int>.of(a).a;
    sink(r);
  };
  ctxCl();
}

class Pairctrl_1__iface<T> {
  final T a;
  Pairctrl_1__iface.of(this.a);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = new Pairctrl_1__iface<int>.of(a).a;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:206:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Pairctrl_1__field<T> {
  final T a;
  Pairctrl_1__field.of(this.a);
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
  final r = new Pairctrl_1__field<int>.of(a).a;
  sink(r);
}

class Pairctrl_1__elem<T> {
  final T a;
  Pairctrl_1__elem.of(this.a);
}

void ctrl_1__elem() {
  p('fixture.dart:239:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__elem<int>.of(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_arg_field__call': flow_named_arg_field__call, 'flow_named_arg_field__generic': flow_named_arg_field__generic, 'flow_named_arg_field__closure': flow_named_arg_field__closure, 'flow_named_arg_field__iface': flow_named_arg_field__iface, 'flow_named_arg_field__field': flow_named_arg_field__field, 'flow_named_arg_field__elem': flow_named_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
