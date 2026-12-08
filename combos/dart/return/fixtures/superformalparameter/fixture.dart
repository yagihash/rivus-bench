import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Spflow_superformal_arg_field__call {
  final int a;

  Spflow_superformal_arg_field__call(this.a) {
    p('fixture.dart:13:3 Spflow_superformal_arg_field__call');
  }
}

class Sqflow_superformal_arg_field__call extends Spflow_superformal_arg_field__call {
  Sqflow_superformal_arg_field__call(super.a);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:22:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__call(a).a;
  return r;
}

void flow_superformal_arg_field__call() {
  p('fixture.dart:30:6 flow_superformal_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Spflow_superformal_arg_field__generic {
  final int a;

  Spflow_superformal_arg_field__generic(this.a) {
    p('fixture.dart:40:3 Spflow_superformal_arg_field__generic');
  }
}

class Sqflow_superformal_arg_field__generic extends Spflow_superformal_arg_field__generic {
  Sqflow_superformal_arg_field__generic(super.a);
}

void flow_superformal_arg_field__generic() {
  p('fixture.dart:49:6 flow_superformal_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:56:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__generic(a).a;
  return r;
}

class Spflow_superformal_arg_field__closure {
  final int a;

  Spflow_superformal_arg_field__closure(this.a) {
    p('fixture.dart:68:3 Spflow_superformal_arg_field__closure');
  }
}

class Sqflow_superformal_arg_field__closure extends Spflow_superformal_arg_field__closure {
  Sqflow_superformal_arg_field__closure(super.a);
}

void flow_superformal_arg_field__closure() {
  p('fixture.dart:77:6 flow_superformal_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:80:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Spflow_superformal_arg_field__iface {
  final int a;

  Spflow_superformal_arg_field__iface(this.a) {
    p('fixture.dart:94:3 Spflow_superformal_arg_field__iface');
  }
}

class Sqflow_superformal_arg_field__iface extends Spflow_superformal_arg_field__iface {
  Sqflow_superformal_arg_field__iface(super.a);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:108:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__iface(a).a;
    return r;
  }
}

void flow_superformal_arg_field__iface() {
  p('fixture.dart:117:6 flow_superformal_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Spflow_superformal_arg_field__field {
  final int a;

  Spflow_superformal_arg_field__field(this.a) {
    p('fixture.dart:128:3 Spflow_superformal_arg_field__field');
  }
}

class Sqflow_superformal_arg_field__field extends Spflow_superformal_arg_field__field {
  Sqflow_superformal_arg_field__field(super.a);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:140:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__field(a).a;
    this.f = r;
  }
}

void flow_superformal_arg_field__field() {
  p('fixture.dart:149:6 flow_superformal_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Spflow_superformal_arg_field__elem {
  final int a;

  Spflow_superformal_arg_field__elem(this.a) {
    p('fixture.dart:161:3 Spflow_superformal_arg_field__elem');
  }
}

class Sqflow_superformal_arg_field__elem extends Spflow_superformal_arg_field__elem {
  Sqflow_superformal_arg_field__elem(super.a);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:170:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__elem(a).a;
  return <int>[r];
}

void flow_superformal_arg_field__elem() {
  p('fixture.dart:178:6 flow_superformal_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Spctrl_1__call {
  final int a;

  Spctrl_1__call(this.a) {
    p('fixture.dart:189:3 Spctrl_1__call');
  }
}

class Sqctrl_1__call extends Spctrl_1__call {
  Sqctrl_1__call(super.a);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:198:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__call(a).a;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:206:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Spctrl_1__generic {
  final int a;

  Spctrl_1__generic(this.a) {
    p('fixture.dart:216:3 Spctrl_1__generic');
  }
}

class Sqctrl_1__generic extends Spctrl_1__generic {
  Sqctrl_1__generic(super.a);
}

void ctrl_1__generic() {
  p('fixture.dart:225:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:232:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__generic(a).a;
  return r;
}

class Spctrl_1__closure {
  final int a;

  Spctrl_1__closure(this.a) {
    p('fixture.dart:244:3 Spctrl_1__closure');
  }
}

class Sqctrl_1__closure extends Spctrl_1__closure {
  Sqctrl_1__closure(super.a);
}

void ctrl_1__closure() {
  p('fixture.dart:253:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:256:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Spctrl_1__iface {
  final int a;

  Spctrl_1__iface(this.a) {
    p('fixture.dart:270:3 Spctrl_1__iface');
  }
}

class Sqctrl_1__iface extends Spctrl_1__iface {
  Sqctrl_1__iface(super.a);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:284:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__iface(a).a;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:293:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Spctrl_1__field {
  final int a;

  Spctrl_1__field(this.a) {
    p('fixture.dart:304:3 Spctrl_1__field');
  }
}

class Sqctrl_1__field extends Spctrl_1__field {
  Sqctrl_1__field(super.a);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:316:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__field(a).a;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:325:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Spctrl_1__elem {
  final int a;

  Spctrl_1__elem(this.a) {
    p('fixture.dart:337:3 Spctrl_1__elem');
  }
}

class Sqctrl_1__elem extends Spctrl_1__elem {
  Sqctrl_1__elem(super.a);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:346:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__elem(a).a;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:354:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__call': flow_superformal_arg_field__call, 'flow_superformal_arg_field__generic': flow_superformal_arg_field__generic, 'flow_superformal_arg_field__closure': flow_superformal_arg_field__closure, 'flow_superformal_arg_field__iface': flow_superformal_arg_field__iface, 'flow_superformal_arg_field__field': flow_superformal_arg_field__field, 'flow_superformal_arg_field__elem': flow_superformal_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
