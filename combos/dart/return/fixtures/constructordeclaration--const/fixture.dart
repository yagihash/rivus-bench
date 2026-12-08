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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__call(a).sum;
  return r;
}

void flow_const_arg_getter__call() {
  p('fixture.dart:29:6 flow_const_arg_getter__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Kflow_const_arg_getter__generic {
  final int a;
  final int b;
  const Kflow_const_arg_getter__generic(this.a) : b = 0;

  int get sum {
    p('fixture.dart:41:11 Kflow_const_arg_getter__generic.sum');
    return a + b;
  }
}

void flow_const_arg_getter__generic() {
  p('fixture.dart:47:6 flow_const_arg_getter__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:54:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__generic(a).sum;
  return r;
}

class Kflow_const_arg_getter__closure {
  final int a;
  final int b;
  const Kflow_const_arg_getter__closure(this.a) : b = 0;

  int get sum {
    p('fixture.dart:68:11 Kflow_const_arg_getter__closure.sum');
    return a + b;
  }
}

void flow_const_arg_getter__closure() {
  p('fixture.dart:74:6 flow_const_arg_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:77:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__closure(a).sum;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Kflow_const_arg_getter__iface {
  final int a;
  final int b;
  const Kflow_const_arg_getter__iface(this.a) : b = 0;

  int get sum {
    p('fixture.dart:93:11 Kflow_const_arg_getter__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:104:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__iface(a).sum;
    return r;
  }
}

void flow_const_arg_getter__iface() {
  p('fixture.dart:113:6 flow_const_arg_getter__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Kflow_const_arg_getter__field {
  final int a;
  final int b;
  const Kflow_const_arg_getter__field(this.a) : b = 0;

  int get sum {
    p('fixture.dart:126:11 Kflow_const_arg_getter__field.sum');
    return a + b;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:135:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__field(a).sum;
    this.f = r;
  }
}

void flow_const_arg_getter__field() {
  p('fixture.dart:144:6 flow_const_arg_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Kflow_const_arg_getter__elem {
  final int a;
  final int b;
  const Kflow_const_arg_getter__elem(this.a) : b = 0;

  int get sum {
    p('fixture.dart:158:11 Kflow_const_arg_getter__elem.sum');
    return a + b;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:164:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__elem(a).sum;
  return <int>[r];
}

void flow_const_arg_getter__elem() {
  p('fixture.dart:172:6 flow_const_arg_getter__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Kctrl_1__call {
  final int a;
  final int b;
  const Kctrl_1__call(this.a) : b = 0;

  int get sum {
    p('fixture.dart:185:11 Kctrl_1__call.sum');
    return a + b;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:191:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__call(a).sum;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:199:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Kctrl_1__generic {
  final int a;
  final int b;
  const Kctrl_1__generic(this.a) : b = 0;

  int get sum {
    p('fixture.dart:211:11 Kctrl_1__generic.sum');
    return a + b;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:217:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:224:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__generic(a).sum;
  return r;
}

class Kctrl_1__closure {
  final int a;
  final int b;
  const Kctrl_1__closure(this.a) : b = 0;

  int get sum {
    p('fixture.dart:238:11 Kctrl_1__closure.sum');
    return a + b;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:244:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:247:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__closure(a).sum;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Kctrl_1__iface {
  final int a;
  final int b;
  const Kctrl_1__iface(this.a) : b = 0;

  int get sum {
    p('fixture.dart:263:11 Kctrl_1__iface.sum');
    return a + b;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:274:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__iface(a).sum;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:283:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Kctrl_1__field {
  final int a;
  final int b;
  const Kctrl_1__field(this.a) : b = 0;

  int get sum {
    p('fixture.dart:296:11 Kctrl_1__field.sum');
    return a + b;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:305:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__field(a).sum;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:314:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Kctrl_1__elem {
  final int a;
  final int b;
  const Kctrl_1__elem(this.a) : b = 0;

  int get sum {
    p('fixture.dart:328:11 Kctrl_1__elem.sum');
    return a + b;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:334:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__elem(a).sum;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:342:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter__call': flow_const_arg_getter__call, 'flow_const_arg_getter__generic': flow_const_arg_getter__generic, 'flow_const_arg_getter__closure': flow_const_arg_getter__closure, 'flow_const_arg_getter__iface': flow_const_arg_getter__iface, 'flow_const_arg_getter__field': flow_const_arg_getter__field, 'flow_const_arg_getter__elem': flow_const_arg_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
