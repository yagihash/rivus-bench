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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:22:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__call(a).a;
  sink(r);
}

void flow_superformal_arg_field__call() {
  p('fixture.dart:30:6 flow_superformal_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Spflow_superformal_arg_field__generic {
  final int a;

  Spflow_superformal_arg_field__generic(this.a) {
    p('fixture.dart:39:3 Spflow_superformal_arg_field__generic');
  }
}

class Sqflow_superformal_arg_field__generic extends Spflow_superformal_arg_field__generic {
  Sqflow_superformal_arg_field__generic(super.a);
}

void flow_superformal_arg_field__generic() {
  p('fixture.dart:48:6 flow_superformal_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:54:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__generic(a).a;
  sink(r);
}

class Spflow_superformal_arg_field__closure {
  final int a;

  Spflow_superformal_arg_field__closure(this.a) {
    p('fixture.dart:66:3 Spflow_superformal_arg_field__closure');
  }
}

class Sqflow_superformal_arg_field__closure extends Spflow_superformal_arg_field__closure {
  Sqflow_superformal_arg_field__closure(super.a);
}

void flow_superformal_arg_field__closure() {
  p('fixture.dart:75:6 flow_superformal_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:78:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Spflow_superformal_arg_field__iface {
  final int a;

  Spflow_superformal_arg_field__iface(this.a) {
    p('fixture.dart:91:3 Spflow_superformal_arg_field__iface');
  }
}

class Sqflow_superformal_arg_field__iface extends Spflow_superformal_arg_field__iface {
  Sqflow_superformal_arg_field__iface(super.a);
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:105:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__iface(a).a;
    sink(r);
  }
}

void flow_superformal_arg_field__iface() {
  p('fixture.dart:114:6 flow_superformal_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Spflow_superformal_arg_field__field {
  final int a;

  Spflow_superformal_arg_field__field(this.a) {
    p('fixture.dart:124:3 Spflow_superformal_arg_field__field');
  }
}

class Sqflow_superformal_arg_field__field extends Spflow_superformal_arg_field__field {
  Sqflow_superformal_arg_field__field(super.a);
}

class CtxBoxE {
  int f = 0;
}

void flow_superformal_arg_field__field() {
  p('fixture.dart:137:6 flow_superformal_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__field(a).a;
  sink(r);
}

class Spflow_superformal_arg_field__elem {
  final int a;

  Spflow_superformal_arg_field__elem(this.a) {
    p('fixture.dart:152:3 Spflow_superformal_arg_field__elem');
  }
}

class Sqflow_superformal_arg_field__elem extends Spflow_superformal_arg_field__elem {
  Sqflow_superformal_arg_field__elem(super.a);
}

void flow_superformal_arg_field__elem() {
  p('fixture.dart:161:6 flow_superformal_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__elem(a).a;
  sink(r);
}

class Spctrl_1__call {
  final int a;

  Spctrl_1__call(this.a) {
    p('fixture.dart:175:3 Spctrl_1__call');
  }
}

class Sqctrl_1__call extends Spctrl_1__call {
  Sqctrl_1__call(super.a);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:184:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__call(a).a;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:192:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Spctrl_1__generic {
  final int a;

  Spctrl_1__generic(this.a) {
    p('fixture.dart:201:3 Spctrl_1__generic');
  }
}

class Sqctrl_1__generic extends Spctrl_1__generic {
  Sqctrl_1__generic(super.a);
}

void ctrl_1__generic() {
  p('fixture.dart:210:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:216:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__generic(a).a;
  sink(r);
}

class Spctrl_1__closure {
  final int a;

  Spctrl_1__closure(this.a) {
    p('fixture.dart:228:3 Spctrl_1__closure');
  }
}

class Sqctrl_1__closure extends Spctrl_1__closure {
  Sqctrl_1__closure(super.a);
}

void ctrl_1__closure() {
  p('fixture.dart:237:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:240:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__closure(a).a;
    sink(r);
  };
  ctxCl();
}

class Spctrl_1__iface {
  final int a;

  Spctrl_1__iface(this.a) {
    p('fixture.dart:253:3 Spctrl_1__iface');
  }
}

class Sqctrl_1__iface extends Spctrl_1__iface {
  Sqctrl_1__iface(super.a);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:267:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__iface(a).a;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:276:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Spctrl_1__field {
  final int a;

  Spctrl_1__field(this.a) {
    p('fixture.dart:286:3 Spctrl_1__field');
  }
}

class Sqctrl_1__field extends Spctrl_1__field {
  Sqctrl_1__field(super.a);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:299:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__field(a).a;
  sink(r);
}

class Spctrl_1__elem {
  final int a;

  Spctrl_1__elem(this.a) {
    p('fixture.dart:314:3 Spctrl_1__elem');
  }
}

class Sqctrl_1__elem extends Spctrl_1__elem {
  Sqctrl_1__elem(super.a);
}

void ctrl_1__elem() {
  p('fixture.dart:323:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__elem(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__call': flow_superformal_arg_field__call, 'flow_superformal_arg_field__generic': flow_superformal_arg_field__generic, 'flow_superformal_arg_field__closure': flow_superformal_arg_field__closure, 'flow_superformal_arg_field__iface': flow_superformal_arg_field__iface, 'flow_superformal_arg_field__field': flow_superformal_arg_field__field, 'flow_superformal_arg_field__elem': flow_superformal_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
