import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Heldflow_class_method_arg__call {
  int give(int v) {
    p('fixture.dart:11:7 Heldflow_class_method_arg__call.give');
    return v;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:17:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__call();
  final r = h.give(a);
  return r;
}

void flow_class_method_arg__call() {
  p('fixture.dart:26:6 flow_class_method_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Heldflow_class_method_arg__generic {
  int give(int v) {
    p('fixture.dart:34:7 Heldflow_class_method_arg__generic.give');
    return v;
  }
}

void flow_class_method_arg__generic() {
  p('fixture.dart:40:6 flow_class_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:47:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__generic();
  final r = h.give(a);
  return r;
}

class Heldflow_class_method_arg__closure {
  int give(int v) {
    p('fixture.dart:58:7 Heldflow_class_method_arg__closure.give');
    return v;
  }
}

void flow_class_method_arg__closure() {
  p('fixture.dart:64:6 flow_class_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Heldflow_class_method_arg__closure();
    final r = h.give(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Heldflow_class_method_arg__iface {
  int give(int v) {
    p('fixture.dart:80:7 Heldflow_class_method_arg__iface.give');
    return v;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:91:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Heldflow_class_method_arg__iface();
    final r = h.give(a);
    return r;
  }
}

void flow_class_method_arg__iface() {
  p('fixture.dart:101:6 flow_class_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Heldflow_class_method_arg__field {
  int give(int v) {
    p('fixture.dart:110:7 Heldflow_class_method_arg__field.give');
    return v;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:119:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Heldflow_class_method_arg__field();
    final r = h.give(a);
    this.f = r;
  }
}

void flow_class_method_arg__field() {
  p('fixture.dart:129:6 flow_class_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Heldflow_class_method_arg__elem {
  int give(int v) {
    p('fixture.dart:139:7 Heldflow_class_method_arg__elem.give');
    return v;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:145:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__elem();
  final r = h.give(a);
  return <int>[r];
}

void flow_class_method_arg__elem() {
  p('fixture.dart:154:6 flow_class_method_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Heldctrl_1__call {
  int give(int v) {
    p('fixture.dart:163:7 Heldctrl_1__call.give');
    return v;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:169:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__call();
  final r = h.give(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Heldctrl_1__generic {
  int give(int v) {
    p('fixture.dart:186:7 Heldctrl_1__generic.give');
    return v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:192:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:199:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__generic();
  final r = h.give(a);
  return r;
}

class Heldctrl_1__closure {
  int give(int v) {
    p('fixture.dart:210:7 Heldctrl_1__closure.give');
    return v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:216:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:219:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Heldctrl_1__closure();
    final r = h.give(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Heldctrl_1__iface {
  int give(int v) {
    p('fixture.dart:232:7 Heldctrl_1__iface.give');
    return v;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:243:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Heldctrl_1__iface();
    final r = h.give(a);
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

class Heldctrl_1__field {
  int give(int v) {
    p('fixture.dart:262:7 Heldctrl_1__field.give');
    return v;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:271:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Heldctrl_1__field();
    final r = h.give(a);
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

class Heldctrl_1__elem {
  int give(int v) {
    p('fixture.dart:291:7 Heldctrl_1__elem.give');
    return v;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:297:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__elem();
  final r = h.give(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:306:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_class_method_arg__call': flow_class_method_arg__call, 'flow_class_method_arg__generic': flow_class_method_arg__generic, 'flow_class_method_arg__closure': flow_class_method_arg__closure, 'flow_class_method_arg__iface': flow_class_method_arg__iface, 'flow_class_method_arg__field': flow_class_method_arg__field, 'flow_class_method_arg__elem': flow_class_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
