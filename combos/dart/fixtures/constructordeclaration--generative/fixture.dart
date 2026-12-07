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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__call(a).w;
  sink(r);
}

void flow_generative_arg_field__call() {
  p('fixture.dart:26:6 flow_generative_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Ptflow_generative_arg_field__generic {
  final int w;

  Ptflow_generative_arg_field__generic(int v) : w = v {
    p('fixture.dart:35:3 Ptflow_generative_arg_field__generic');
  }
}

void flow_generative_arg_field__generic() {
  p('fixture.dart:40:6 flow_generative_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__generic(a).w;
  sink(r);
}

class Ptflow_generative_arg_field__closure {
  final int w;

  Ptflow_generative_arg_field__closure(int v) : w = v {
    p('fixture.dart:58:3 Ptflow_generative_arg_field__closure');
  }
}

void flow_generative_arg_field__closure() {
  p('fixture.dart:63:6 flow_generative_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:66:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__closure(a).w;
    sink(r);
  };
  ctxCl();
}

class Ptflow_generative_arg_field__iface {
  final int w;

  Ptflow_generative_arg_field__iface(int v) : w = v {
    p('fixture.dart:79:3 Ptflow_generative_arg_field__iface');
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:89:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__iface(a).w;
    sink(r);
  }
}

void flow_generative_arg_field__iface() {
  p('fixture.dart:98:6 flow_generative_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Ptflow_generative_arg_field__field {
  final int w;

  Ptflow_generative_arg_field__field(int v) : w = v {
    p('fixture.dart:108:3 Ptflow_generative_arg_field__field');
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_generative_arg_field__field() {
  p('fixture.dart:117:6 flow_generative_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__field(a).w;
  sink(r);
}

class Ptflow_generative_arg_field__elem {
  final int w;

  Ptflow_generative_arg_field__elem(int v) : w = v {
    p('fixture.dart:132:3 Ptflow_generative_arg_field__elem');
  }
}

void flow_generative_arg_field__elem() {
  p('fixture.dart:137:6 flow_generative_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__elem(a).w;
  sink(r);
}

class Ptctrl_1__call {
  final int w;

  Ptctrl_1__call(int v) : w = v {
    p('fixture.dart:151:3 Ptctrl_1__call');
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:156:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__call(a).w;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Ptctrl_1__generic {
  final int w;

  Ptctrl_1__generic(int v) : w = v {
    p('fixture.dart:173:3 Ptctrl_1__generic');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:178:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:184:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__generic(a).w;
  sink(r);
}

class Ptctrl_1__closure {
  final int w;

  Ptctrl_1__closure(int v) : w = v {
    p('fixture.dart:196:3 Ptctrl_1__closure');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:201:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:204:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__closure(a).w;
    sink(r);
  };
  ctxCl();
}

class Ptctrl_1__iface {
  final int w;

  Ptctrl_1__iface(int v) : w = v {
    p('fixture.dart:217:3 Ptctrl_1__iface');
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:227:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Ptctrl_1__iface(a).w;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:236:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Ptctrl_1__field {
  final int w;

  Ptctrl_1__field(int v) : w = v {
    p('fixture.dart:246:3 Ptctrl_1__field');
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:255:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__field(a).w;
  sink(r);
}

class Ptctrl_1__elem {
  final int w;

  Ptctrl_1__elem(int v) : w = v {
    p('fixture.dart:270:3 Ptctrl_1__elem');
  }
}

void ctrl_1__elem() {
  p('fixture.dart:275:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__elem(a).w;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field__call': flow_generative_arg_field__call, 'flow_generative_arg_field__generic': flow_generative_arg_field__generic, 'flow_generative_arg_field__closure': flow_generative_arg_field__closure, 'flow_generative_arg_field__iface': flow_generative_arg_field__iface, 'flow_generative_arg_field__field': flow_generative_arg_field__field, 'flow_generative_arg_field__elem': flow_generative_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
