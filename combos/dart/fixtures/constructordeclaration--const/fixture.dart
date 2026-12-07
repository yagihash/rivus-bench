import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Kflow_const_arg_getter__call {
  final int a;
  final int b;
  const Kflow_const_arg_getter__call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:15:11 Kflow_const_arg_getter__call.sum');
    return a + b;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__call(a).sum;
  sink(r);
}

void flow_const_arg_getter__call() {
  p('fixture.dart:29:6 flow_const_arg_getter__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Kflow_const_arg_getter__generic {
  final int a;
  final int b;
  const Kflow_const_arg_getter__generic(this.a) : b = 0;

  int get sum {
    p('fixture.dart:40:11 Kflow_const_arg_getter__generic.sum');
    return a + b;
  }
}

void flow_const_arg_getter__generic() {
  p('fixture.dart:46:6 flow_const_arg_getter__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__generic(a).sum;
  sink(r);
}

class Kflow_const_arg_getter__closure {
  final int a;
  final int b;
  const Kflow_const_arg_getter__closure(this.a) : b = 0;

  int get sum {
    p('fixture.dart:66:11 Kflow_const_arg_getter__closure.sum');
    return a + b;
  }
}

void flow_const_arg_getter__closure() {
  p('fixture.dart:72:6 flow_const_arg_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:75:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__closure(a).sum;
    sink(r);
  };
  ctxCl();
}

class Kflow_const_arg_getter__iface {
  final int a;
  final int b;
  const Kflow_const_arg_getter__iface(this.a) : b = 0;

  int get sum {
    p('fixture.dart:90:11 Kflow_const_arg_getter__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:101:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__iface(a).sum;
    sink(r);
  }
}

void flow_const_arg_getter__iface() {
  p('fixture.dart:110:6 flow_const_arg_getter__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Kflow_const_arg_getter__field {
  final int a;
  final int b;
  const Kflow_const_arg_getter__field(this.a) : b = 0;

  int get sum {
    p('fixture.dart:122:11 Kflow_const_arg_getter__field.sum');
    return a + b;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_const_arg_getter__field() {
  p('fixture.dart:132:6 flow_const_arg_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__field(a).sum;
  sink(r);
}

class Kflow_const_arg_getter__elem {
  final int a;
  final int b;
  const Kflow_const_arg_getter__elem(this.a) : b = 0;

  int get sum {
    p('fixture.dart:149:11 Kflow_const_arg_getter__elem.sum');
    return a + b;
  }
}

void flow_const_arg_getter__elem() {
  p('fixture.dart:155:6 flow_const_arg_getter__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__elem(a).sum;
  sink(r);
}

class Kctrl_1__call {
  final int a;
  final int b;
  const Kctrl_1__call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:171:11 Kctrl_1__call.sum');
    return a + b;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:177:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__call(a).sum;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:185:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Kctrl_1__generic {
  final int a;
  final int b;
  const Kctrl_1__generic(this.a) : b = 0;

  int get sum {
    p('fixture.dart:196:11 Kctrl_1__generic.sum');
    return a + b;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:202:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:208:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__generic(a).sum;
  sink(r);
}

class Kctrl_1__closure {
  final int a;
  final int b;
  const Kctrl_1__closure(this.a) : b = 0;

  int get sum {
    p('fixture.dart:222:11 Kctrl_1__closure.sum');
    return a + b;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:228:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:231:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__closure(a).sum;
    sink(r);
  };
  ctxCl();
}

class Kctrl_1__iface {
  final int a;
  final int b;
  const Kctrl_1__iface(this.a) : b = 0;

  int get sum {
    p('fixture.dart:246:11 Kctrl_1__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:257:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__iface(a).sum;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:266:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Kctrl_1__field {
  final int a;
  final int b;
  const Kctrl_1__field(this.a) : b = 0;

  int get sum {
    p('fixture.dart:278:11 Kctrl_1__field.sum');
    return a + b;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:288:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__field(a).sum;
  sink(r);
}

class Kctrl_1__elem {
  final int a;
  final int b;
  const Kctrl_1__elem(this.a) : b = 0;

  int get sum {
    p('fixture.dart:305:11 Kctrl_1__elem.sum');
    return a + b;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:311:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__elem(a).sum;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter__call': flow_const_arg_getter__call, 'flow_const_arg_getter__generic': flow_const_arg_getter__generic, 'flow_const_arg_getter__closure': flow_const_arg_getter__closure, 'flow_const_arg_getter__iface': flow_const_arg_getter__iface, 'flow_const_arg_getter__field': flow_const_arg_getter__field, 'flow_const_arg_getter__elem': flow_const_arg_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
