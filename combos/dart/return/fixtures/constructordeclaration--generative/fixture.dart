import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ptflow_generative_arg_field__call {
  final int w;

  Ptflow_generative_arg_field__call(int v) : w = v {
    p('fixture.dart:13:3 Ptflow_generative_arg_field__call');
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__call(a).w;
  return r;
}

void flow_generative_arg_field__call() {
  p('fixture.dart:26:6 flow_generative_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Ptflow_generative_arg_field__generic {
  final int w;

  Ptflow_generative_arg_field__generic(int v) : w = v {
    p('fixture.dart:36:3 Ptflow_generative_arg_field__generic');
  }
}

void flow_generative_arg_field__generic() {
  p('fixture.dart:41:6 flow_generative_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__generic(a).w;
  return r;
}

class Ptflow_generative_arg_field__closure {
  final int w;

  Ptflow_generative_arg_field__closure(int v) : w = v {
    p('fixture.dart:60:3 Ptflow_generative_arg_field__closure');
  }
}

void flow_generative_arg_field__closure() {
  p('fixture.dart:65:6 flow_generative_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:68:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__closure(a).w;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ptflow_generative_arg_field__iface {
  final int w;

  Ptflow_generative_arg_field__iface(int v) : w = v {
    p('fixture.dart:82:3 Ptflow_generative_arg_field__iface');
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:92:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__iface(a).w;
    return r;
  }
}

void flow_generative_arg_field__iface() {
  p('fixture.dart:101:6 flow_generative_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ptflow_generative_arg_field__field {
  final int w;

  Ptflow_generative_arg_field__field(int v) : w = v {
    p('fixture.dart:112:3 Ptflow_generative_arg_field__field');
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:120:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__field(a).w;
    this.f = r;
  }
}

void flow_generative_arg_field__field() {
  p('fixture.dart:129:6 flow_generative_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ptflow_generative_arg_field__elem {
  final int w;

  Ptflow_generative_arg_field__elem(int v) : w = v {
    p('fixture.dart:141:3 Ptflow_generative_arg_field__elem');
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:146:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__elem(a).w;
  return <int>[r];
}

void flow_generative_arg_field__elem() {
  p('fixture.dart:154:6 flow_generative_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Ptctrl_1__call {
  final int w;

  Ptctrl_1__call(int v) : w = v {
    p('fixture.dart:165:3 Ptctrl_1__call');
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:170:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__call(a).w;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Ptctrl_1__generic {
  final int w;

  Ptctrl_1__generic(int v) : w = v {
    p('fixture.dart:188:3 Ptctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:193:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:200:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__generic(a).w;
  return r;
}

class Ptctrl_1__closure {
  final int w;

  Ptctrl_1__closure(int v) : w = v {
    p('fixture.dart:212:3 Ptctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:217:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:220:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__closure(a).w;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Ptctrl_1__iface {
  final int w;

  Ptctrl_1__iface(int v) : w = v {
    p('fixture.dart:234:3 Ptctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:244:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__iface(a).w;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Ptctrl_1__field {
  final int w;

  Ptctrl_1__field(int v) : w = v {
    p('fixture.dart:264:3 Ptctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:272:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__field(a).w;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:281:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Ptctrl_1__elem {
  final int w;

  Ptctrl_1__elem(int v) : w = v {
    p('fixture.dart:293:3 Ptctrl_1__elem');
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:298:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__elem(a).w;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:306:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field__call': flow_generative_arg_field__call, 'flow_generative_arg_field__generic': flow_generative_arg_field__generic, 'flow_generative_arg_field__closure': flow_generative_arg_field__closure, 'flow_generative_arg_field__iface': flow_generative_arg_field__iface, 'flow_generative_arg_field__field': flow_generative_arg_field__field, 'flow_generative_arg_field__elem': flow_generative_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
