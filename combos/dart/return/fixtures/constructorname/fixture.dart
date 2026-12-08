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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__call<int>.of(a).a;
  return r;
}

void flow_named_arg_field__call() {
  p('fixture.dart:23:6 flow_named_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Pairflow_named_arg_field__generic<T> {
  final T a;
  Pairflow_named_arg_field__generic.of(this.a);
}

void flow_named_arg_field__generic() {
  p('fixture.dart:35:6 flow_named_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:42:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__generic<int>.of(a).a;
  return r;
}

class Pairflow_named_arg_field__closure<T> {
  final T a;
  Pairflow_named_arg_field__closure.of(this.a);
}

void flow_named_arg_field__closure() {
  p('fixture.dart:56:6 flow_named_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:59:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = new Pairflow_named_arg_field__closure<int>.of(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Pairflow_named_arg_field__iface<T> {
  final T a;
  Pairflow_named_arg_field__iface.of(this.a);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:80:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = new Pairflow_named_arg_field__iface<int>.of(a).a;
    return r;
  }
}

void flow_named_arg_field__iface() {
  p('fixture.dart:89:6 flow_named_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Pairflow_named_arg_field__field<T> {
  final T a;
  Pairflow_named_arg_field__field.of(this.a);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:105:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = new Pairflow_named_arg_field__field<int>.of(a).a;
    this.f = r;
  }
}

void flow_named_arg_field__field() {
  p('fixture.dart:114:6 flow_named_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Pairflow_named_arg_field__elem<T> {
  final T a;
  Pairflow_named_arg_field__elem.of(this.a);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:128:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__elem<int>.of(a).a;
  return <int>[r];
}

void flow_named_arg_field__elem() {
  p('fixture.dart:136:6 flow_named_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Pairctrl_1__call<T> {
  final T a;
  Pairctrl_1__call.of(this.a);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:149:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__call<int>.of(a).a;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:157:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Pairctrl_1__generic<T> {
  final T a;
  Pairctrl_1__generic.of(this.a);
}

void ctrl_1__generic() {
  p('fixture.dart:169:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:176:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__generic<int>.of(a).a;
  return r;
}

class Pairctrl_1__closure<T> {
  final T a;
  Pairctrl_1__closure.of(this.a);
}

void ctrl_1__closure() {
  p('fixture.dart:190:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:193:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = new Pairctrl_1__closure<int>.of(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Pairctrl_1__iface<T> {
  final T a;
  Pairctrl_1__iface.of(this.a);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:214:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = new Pairctrl_1__iface<int>.of(a).a;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:223:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Pairctrl_1__field<T> {
  final T a;
  Pairctrl_1__field.of(this.a);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:239:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = new Pairctrl_1__field<int>.of(a).a;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:248:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Pairctrl_1__elem<T> {
  final T a;
  Pairctrl_1__elem.of(this.a);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:262:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__elem<int>.of(a).a;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:270:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_arg_field__call': flow_named_arg_field__call, 'flow_named_arg_field__generic': flow_named_arg_field__generic, 'flow_named_arg_field__closure': flow_named_arg_field__closure, 'flow_named_arg_field__iface': flow_named_arg_field__iface, 'flow_named_arg_field__field': flow_named_arg_field__field, 'flow_named_arg_field__elem': flow_named_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
