import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Wmflow_mixin_super_arg__call {
  int pass(int v) {
    p('fixture.dart:11:7 Wmflow_mixin_super_arg__call.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__call with Wmflow_mixin_super_arg__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:19:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__call();
  final r = h.pass(a);
  sink(r);
}

void flow_mixin_super_arg__call() {
  p('fixture.dart:28:6 flow_mixin_super_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

mixin Wmflow_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:35:7 Wmflow_mixin_super_arg__generic.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__generic with Wmflow_mixin_super_arg__generic {}

void flow_mixin_super_arg__generic() {
  p('fixture.dart:43:6 flow_mixin_super_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:60:7 Wmflow_mixin_super_arg__closure.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__closure with Wmflow_mixin_super_arg__closure {}

void flow_mixin_super_arg__closure() {
  p('fixture.dart:68:6 flow_mixin_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Wmflow_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:83:7 Wmflow_mixin_super_arg__iface.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__iface with Wmflow_mixin_super_arg__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:96:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_mixin_super_arg__iface() {
  p('fixture.dart:106:6 flow_mixin_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

mixin Wmflow_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:114:7 Wmflow_mixin_super_arg__field.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__field with Wmflow_mixin_super_arg__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_super_arg__field() {
  p('fixture.dart:126:6 flow_mixin_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__field();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:140:7 Wmflow_mixin_super_arg__elem.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__elem with Wmflow_mixin_super_arg__elem {}

void flow_mixin_super_arg__elem() {
  p('fixture.dart:148:6 flow_mixin_super_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__call {
  int pass(int v) {
    p('fixture.dart:161:7 Wmctrl_1__call.pass');
    return v;
  }
}

class Whctrl_1__call with Wmctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:169:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

mixin Wmctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:185:7 Wmctrl_1__generic.pass');
    return v;
  }
}

class Whctrl_1__generic with Wmctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:193:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:199:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:210:7 Wmctrl_1__closure.pass');
    return v;
  }
}

class Whctrl_1__closure with Wmctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:218:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:221:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Wmctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:233:7 Wmctrl_1__iface.pass');
    return v;
  }
}

class Whctrl_1__iface with Wmctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:246:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:256:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

mixin Wmctrl_1__field {
  int pass(int v) {
    p('fixture.dart:264:7 Wmctrl_1__field.pass');
    return v;
  }
}

class Whctrl_1__field with Wmctrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:276:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:290:7 Wmctrl_1__elem.pass');
    return v;
  }
}

class Whctrl_1__elem with Wmctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:298:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_super_arg__call': flow_mixin_super_arg__call, 'flow_mixin_super_arg__generic': flow_mixin_super_arg__generic, 'flow_mixin_super_arg__closure': flow_mixin_super_arg__closure, 'flow_mixin_super_arg__iface': flow_mixin_super_arg__iface, 'flow_mixin_super_arg__field': flow_mixin_super_arg__field, 'flow_mixin_super_arg__elem': flow_mixin_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
