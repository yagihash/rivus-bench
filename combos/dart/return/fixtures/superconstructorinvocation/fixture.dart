import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Sbflow_super_call_arg_field__call {
  final int a;

  Sbflow_super_call_arg_field__call(this.a) {
    p('fixture.dart:13:3 Sbflow_super_call_arg_field__call');
  }
}

class Sdflow_super_call_arg_field__call extends Sbflow_super_call_arg_field__call {
  Sdflow_super_call_arg_field__call(int v)
      : super(v);
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:23:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__call(a).a;
  return r;
}

void flow_super_call_arg_field__call() {
  p('fixture.dart:31:6 flow_super_call_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Sbflow_super_call_arg_field__generic {
  final int a;

  Sbflow_super_call_arg_field__generic(this.a) {
    p('fixture.dart:41:3 Sbflow_super_call_arg_field__generic');
  }
}

class Sdflow_super_call_arg_field__generic extends Sbflow_super_call_arg_field__generic {
  Sdflow_super_call_arg_field__generic(int v)
      : super(v);
}

void flow_super_call_arg_field__generic() {
  p('fixture.dart:51:6 flow_super_call_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:58:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__generic(a).a;
  return r;
}

class Sbflow_super_call_arg_field__closure {
  final int a;

  Sbflow_super_call_arg_field__closure(this.a) {
    p('fixture.dart:70:3 Sbflow_super_call_arg_field__closure');
  }
}

class Sdflow_super_call_arg_field__closure extends Sbflow_super_call_arg_field__closure {
  Sdflow_super_call_arg_field__closure(int v)
      : super(v);
}

void flow_super_call_arg_field__closure() {
  p('fixture.dart:80:6 flow_super_call_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:83:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Sbflow_super_call_arg_field__iface {
  final int a;

  Sbflow_super_call_arg_field__iface(this.a) {
    p('fixture.dart:97:3 Sbflow_super_call_arg_field__iface');
  }
}

class Sdflow_super_call_arg_field__iface extends Sbflow_super_call_arg_field__iface {
  Sdflow_super_call_arg_field__iface(int v)
      : super(v);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:112:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__iface(a).a;
    return r;
  }
}

void flow_super_call_arg_field__iface() {
  p('fixture.dart:121:6 flow_super_call_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Sbflow_super_call_arg_field__field {
  final int a;

  Sbflow_super_call_arg_field__field(this.a) {
    p('fixture.dart:132:3 Sbflow_super_call_arg_field__field');
  }
}

class Sdflow_super_call_arg_field__field extends Sbflow_super_call_arg_field__field {
  Sdflow_super_call_arg_field__field(int v)
      : super(v);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:145:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__field(a).a;
    this.f = r;
  }
}

void flow_super_call_arg_field__field() {
  p('fixture.dart:154:6 flow_super_call_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Sbflow_super_call_arg_field__elem {
  final int a;

  Sbflow_super_call_arg_field__elem(this.a) {
    p('fixture.dart:166:3 Sbflow_super_call_arg_field__elem');
  }
}

class Sdflow_super_call_arg_field__elem extends Sbflow_super_call_arg_field__elem {
  Sdflow_super_call_arg_field__elem(int v)
      : super(v);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:176:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__elem(a).a;
  return <int>[r];
}

void flow_super_call_arg_field__elem() {
  p('fixture.dart:184:6 flow_super_call_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Sbctrl_1__call {
  final int a;

  Sbctrl_1__call(this.a) {
    p('fixture.dart:195:3 Sbctrl_1__call');
  }
}

class Sdctrl_1__call extends Sbctrl_1__call {
  Sdctrl_1__call(int v)
      : super(v);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:205:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__call(a).a;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:213:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Sbctrl_1__generic {
  final int a;

  Sbctrl_1__generic(this.a) {
    p('fixture.dart:223:3 Sbctrl_1__generic');
  }
}

class Sdctrl_1__generic extends Sbctrl_1__generic {
  Sdctrl_1__generic(int v)
      : super(v);
}

void ctrl_1__generic() {
  p('fixture.dart:233:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:240:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__generic(a).a;
  return r;
}

class Sbctrl_1__closure {
  final int a;

  Sbctrl_1__closure(this.a) {
    p('fixture.dart:252:3 Sbctrl_1__closure');
  }
}

class Sdctrl_1__closure extends Sbctrl_1__closure {
  Sdctrl_1__closure(int v)
      : super(v);
}

void ctrl_1__closure() {
  p('fixture.dart:262:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:265:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__closure(a).a;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Sbctrl_1__iface {
  final int a;

  Sbctrl_1__iface(this.a) {
    p('fixture.dart:279:3 Sbctrl_1__iface');
  }
}

class Sdctrl_1__iface extends Sbctrl_1__iface {
  Sdctrl_1__iface(int v)
      : super(v);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:294:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__iface(a).a;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:303:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Sbctrl_1__field {
  final int a;

  Sbctrl_1__field(this.a) {
    p('fixture.dart:314:3 Sbctrl_1__field');
  }
}

class Sdctrl_1__field extends Sbctrl_1__field {
  Sdctrl_1__field(int v)
      : super(v);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:327:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__field(a).a;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:336:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Sbctrl_1__elem {
  final int a;

  Sbctrl_1__elem(this.a) {
    p('fixture.dart:348:3 Sbctrl_1__elem');
  }
}

class Sdctrl_1__elem extends Sbctrl_1__elem {
  Sdctrl_1__elem(int v)
      : super(v);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:358:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__elem(a).a;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:366:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field__call': flow_super_call_arg_field__call, 'flow_super_call_arg_field__generic': flow_super_call_arg_field__generic, 'flow_super_call_arg_field__closure': flow_super_call_arg_field__closure, 'flow_super_call_arg_field__iface': flow_super_call_arg_field__iface, 'flow_super_call_arg_field__field': flow_super_call_arg_field__field, 'flow_super_call_arg_field__elem': flow_super_call_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
