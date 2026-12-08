import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_tearoff_arg_field__call {
  final int n;
  Bxflow_tearoff_arg_field__call.named(this.n);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:15:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__call.named;
  final r = f(a).n;
  return r;
}

void flow_tearoff_arg_field__call() {
  p('fixture.dart:24:6 flow_tearoff_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bxflow_tearoff_arg_field__generic {
  final int n;
  Bxflow_tearoff_arg_field__generic.named(this.n);
}

void flow_tearoff_arg_field__generic() {
  p('fixture.dart:36:6 flow_tearoff_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:43:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__generic.named;
  final r = f(a).n;
  return r;
}

class Bxflow_tearoff_arg_field__closure {
  final int n;
  Bxflow_tearoff_arg_field__closure.named(this.n);
}

void flow_tearoff_arg_field__closure() {
  p('fixture.dart:58:6 flow_tearoff_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__closure.named;
    final r = f(a).n;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxflow_tearoff_arg_field__iface {
  final int n;
  Bxflow_tearoff_arg_field__iface.named(this.n);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:83:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__iface.named;
    final r = f(a).n;
    return r;
  }
}

void flow_tearoff_arg_field__iface() {
  p('fixture.dart:93:6 flow_tearoff_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxflow_tearoff_arg_field__field {
  final int n;
  Bxflow_tearoff_arg_field__field.named(this.n);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__field.named;
    final r = f(a).n;
    this.f = r;
  }
}

void flow_tearoff_arg_field__field() {
  p('fixture.dart:119:6 flow_tearoff_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxflow_tearoff_arg_field__elem {
  final int n;
  Bxflow_tearoff_arg_field__elem.named(this.n);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:133:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__elem.named;
  final r = f(a).n;
  return <int>[r];
}

void flow_tearoff_arg_field__elem() {
  p('fixture.dart:142:6 flow_tearoff_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxctrl_1__call {
  final int n;
  Bxctrl_1__call.named(this.n);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:155:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__call.named;
  final r = f(a).n;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__generic {
  final int n;
  Bxctrl_1__generic.named(this.n);
}

void ctrl_1__generic() {
  p('fixture.dart:176:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:183:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__generic.named;
  final r = f(a).n;
  return r;
}

class Bxctrl_1__closure {
  final int n;
  Bxctrl_1__closure.named(this.n);
}

void ctrl_1__closure() {
  p('fixture.dart:198:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:201:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__closure.named;
    final r = f(a).n;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxctrl_1__iface {
  final int n;
  Bxctrl_1__iface.named(this.n);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:223:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__iface.named;
    final r = f(a).n;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:233:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxctrl_1__field {
  final int n;
  Bxctrl_1__field.named(this.n);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:249:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__field.named;
    final r = f(a).n;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxctrl_1__elem {
  final int n;
  Bxctrl_1__elem.named(this.n);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:273:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__elem.named;
  final r = f(a).n;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:282:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field__call': flow_tearoff_arg_field__call, 'flow_tearoff_arg_field__generic': flow_tearoff_arg_field__generic, 'flow_tearoff_arg_field__closure': flow_tearoff_arg_field__closure, 'flow_tearoff_arg_field__iface': flow_tearoff_arg_field__iface, 'flow_tearoff_arg_field__field': flow_tearoff_arg_field__field, 'flow_tearoff_arg_field__elem': flow_tearoff_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
