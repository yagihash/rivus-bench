import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dshflow_static_call__call {
  final int n;
  Dshflow_static_call__call(this.n);
  static Dshflow_static_call__call make(int n) {
    p('fixture.dart:13:36 Dshflow_static_call__call.make');
    final r = Dshflow_static_call__call(n);
    return r;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:20:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__call b = .make(a);
  return b.n;
}

void flow_static_call__call() {
  p('fixture.dart:28:6 flow_static_call__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Dshflow_static_call__generic {
  final int n;
  Dshflow_static_call__generic(this.n);
  static Dshflow_static_call__generic make(int n) {
    p('fixture.dart:38:39 Dshflow_static_call__generic.make');
    final r = Dshflow_static_call__generic(n);
    return r;
  }
}

void flow_static_call__generic() {
  p('fixture.dart:45:6 flow_static_call__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__generic b = .make(a);
  return b.n;
}

class Dshflow_static_call__closure {
  final int n;
  Dshflow_static_call__closure(this.n);
  static Dshflow_static_call__closure make(int n) {
    p('fixture.dart:64:39 Dshflow_static_call__closure.make');
    final r = Dshflow_static_call__closure(n);
    return r;
  }
}

void flow_static_call__closure() {
  p('fixture.dart:71:6 flow_static_call__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:74:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__closure b = .make(a);
    return b.n;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Dshflow_static_call__iface {
  final int n;
  Dshflow_static_call__iface(this.n);
  static Dshflow_static_call__iface make(int n) {
    p('fixture.dart:88:37 Dshflow_static_call__iface.make');
    final r = Dshflow_static_call__iface(n);
    return r;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:100:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__iface b = .make(a);
    return b.n;
  }
}

void flow_static_call__iface() {
  p('fixture.dart:109:6 flow_static_call__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Dshflow_static_call__field {
  final int n;
  Dshflow_static_call__field(this.n);
  static Dshflow_static_call__field make(int n) {
    p('fixture.dart:120:37 Dshflow_static_call__field.make');
    final r = Dshflow_static_call__field(n);
    return r;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:130:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final Dshflow_static_call__field b = .make(a);
    this.f = b.n;
  }
}

void flow_static_call__field() {
  p('fixture.dart:139:6 flow_static_call__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Dshflow_static_call__elem {
  final int n;
  Dshflow_static_call__elem(this.n);
  static Dshflow_static_call__elem make(int n) {
    p('fixture.dart:151:36 Dshflow_static_call__elem.make');
    final r = Dshflow_static_call__elem(n);
    return r;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:158:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__elem b = .make(a);
  return <int>[b.n];
}

void flow_static_call__elem() {
  p('fixture.dart:166:6 flow_static_call__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Dshctrl_1__call {
  final int n;
  Dshctrl_1__call(this.n);
  static Dshctrl_1__call make(int n) {
    p('fixture.dart:177:26 Dshctrl_1__call.make');
    final r = Dshctrl_1__call(n);
    return r;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:184:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__call b = .make(a);
  return b.n;
}

void ctrl_1__call() {
  p('fixture.dart:192:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Dshctrl_1__generic {
  final int n;
  Dshctrl_1__generic(this.n);
  static Dshctrl_1__generic make(int n) {
    p('fixture.dart:202:29 Dshctrl_1__generic.make');
    final r = Dshctrl_1__generic(n);
    return r;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:209:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:216:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__generic b = .make(a);
  return b.n;
}

class Dshctrl_1__closure {
  final int n;
  Dshctrl_1__closure(this.n);
  static Dshctrl_1__closure make(int n) {
    p('fixture.dart:228:29 Dshctrl_1__closure.make');
    final r = Dshctrl_1__closure(n);
    return r;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:235:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:238:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__closure b = .make(a);
    return b.n;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Dshctrl_1__iface {
  final int n;
  Dshctrl_1__iface(this.n);
  static Dshctrl_1__iface make(int n) {
    p('fixture.dart:252:27 Dshctrl_1__iface.make');
    final r = Dshctrl_1__iface(n);
    return r;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:264:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__iface b = .make(a);
    return b.n;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:273:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Dshctrl_1__field {
  final int n;
  Dshctrl_1__field(this.n);
  static Dshctrl_1__field make(int n) {
    p('fixture.dart:284:27 Dshctrl_1__field.make');
    final r = Dshctrl_1__field(n);
    return r;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:294:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final Dshctrl_1__field b = .make(a);
    this.f = b.n;
  }
}

void ctrl_1__field() {
  p('fixture.dart:303:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Dshctrl_1__elem {
  final int n;
  Dshctrl_1__elem(this.n);
  static Dshctrl_1__elem make(int n) {
    p('fixture.dart:315:26 Dshctrl_1__elem.make');
    final r = Dshctrl_1__elem(n);
    return r;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:322:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__elem b = .make(a);
  return <int>[b.n];
}

void ctrl_1__elem() {
  p('fixture.dart:330:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call__call': flow_static_call__call, 'flow_static_call__generic': flow_static_call__generic, 'flow_static_call__closure': flow_static_call__closure, 'flow_static_call__iface': flow_static_call__iface, 'flow_static_call__field': flow_static_call__field, 'flow_static_call__elem': flow_static_call__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
