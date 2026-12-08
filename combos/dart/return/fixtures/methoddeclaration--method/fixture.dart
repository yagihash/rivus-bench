import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Mtflow_method_arg_result__call {
  int pass(int v) {
    p('fixture.dart:11:7 Mtflow_method_arg_result__call.pass');
    return v;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:17:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__call();
  final r = o.pass(a);
  return r;
}

void flow_method_arg_result__call() {
  p('fixture.dart:26:6 flow_method_arg_result__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Mtflow_method_arg_result__generic {
  int pass(int v) {
    p('fixture.dart:34:7 Mtflow_method_arg_result__generic.pass');
    return v;
  }
}

void flow_method_arg_result__generic() {
  p('fixture.dart:40:6 flow_method_arg_result__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:47:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__generic();
  final r = o.pass(a);
  return r;
}

class Mtflow_method_arg_result__closure {
  int pass(int v) {
    p('fixture.dart:58:7 Mtflow_method_arg_result__closure.pass');
    return v;
  }
}

void flow_method_arg_result__closure() {
  p('fixture.dart:64:6 flow_method_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Mtflow_method_arg_result__closure();
    final r = o.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Mtflow_method_arg_result__iface {
  int pass(int v) {
    p('fixture.dart:80:7 Mtflow_method_arg_result__iface.pass');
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
    final o = Mtflow_method_arg_result__iface();
    final r = o.pass(a);
    return r;
  }
}

void flow_method_arg_result__iface() {
  p('fixture.dart:101:6 flow_method_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Mtflow_method_arg_result__field {
  int pass(int v) {
    p('fixture.dart:110:7 Mtflow_method_arg_result__field.pass');
    return v;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:119:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Mtflow_method_arg_result__field();
    final r = o.pass(a);
    this.f = r;
  }
}

void flow_method_arg_result__field() {
  p('fixture.dart:129:6 flow_method_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Mtflow_method_arg_result__elem {
  int pass(int v) {
    p('fixture.dart:139:7 Mtflow_method_arg_result__elem.pass');
    return v;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:145:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__elem();
  final r = o.pass(a);
  return <int>[r];
}

void flow_method_arg_result__elem() {
  p('fixture.dart:154:6 flow_method_arg_result__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Mtctrl_1__call {
  int pass(int v) {
    p('fixture.dart:163:7 Mtctrl_1__call.pass');
    return v;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:169:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__call();
  final r = o.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Mtctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:186:7 Mtctrl_1__generic.pass');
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
  final o = Mtctrl_1__generic();
  final r = o.pass(a);
  return r;
}

class Mtctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:210:7 Mtctrl_1__closure.pass');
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
    final o = Mtctrl_1__closure();
    final r = o.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Mtctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:232:7 Mtctrl_1__iface.pass');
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
    final o = Mtctrl_1__iface();
    final r = o.pass(a);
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

class Mtctrl_1__field {
  int pass(int v) {
    p('fixture.dart:262:7 Mtctrl_1__field.pass');
    return v;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:271:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Mtctrl_1__field();
    final r = o.pass(a);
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

class Mtctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:291:7 Mtctrl_1__elem.pass');
    return v;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:297:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__elem();
  final r = o.pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:306:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg_result__call': flow_method_arg_result__call, 'flow_method_arg_result__generic': flow_method_arg_result__generic, 'flow_method_arg_result__closure': flow_method_arg_result__closure, 'flow_method_arg_result__iface': flow_method_arg_result__iface, 'flow_method_arg_result__field': flow_method_arg_result__field, 'flow_method_arg_result__elem': flow_method_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
