import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

extension type Mtflow_extension_type_arg__call(int n) implements int {
  int doubled() {
    p('fixture.dart:11:7 Mtflow_extension_type_arg__call.doubled');
    return n + n;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:17:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__call(a);
  final r = m.doubled();
  return r;
}

void flow_extension_type_arg__call() {
  p('fixture.dart:26:6 flow_extension_type_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

extension type Mtflow_extension_type_arg__generic(int n) implements int {
  int doubled() {
    p('fixture.dart:34:7 Mtflow_extension_type_arg__generic.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__generic() {
  p('fixture.dart:40:6 flow_extension_type_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:47:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__generic(a);
  final r = m.doubled();
  return r;
}

extension type Mtflow_extension_type_arg__closure(int n) implements int {
  int doubled() {
    p('fixture.dart:58:7 Mtflow_extension_type_arg__closure.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__closure() {
  p('fixture.dart:64:6 flow_extension_type_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__closure(a);
    final r = m.doubled();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

extension type Mtflow_extension_type_arg__iface(int n) implements int {
  int doubled() {
    p('fixture.dart:80:7 Mtflow_extension_type_arg__iface.doubled');
    return n + n;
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
    final m = Mtflow_extension_type_arg__iface(a);
    final r = m.doubled();
    return r;
  }
}

void flow_extension_type_arg__iface() {
  p('fixture.dart:101:6 flow_extension_type_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

extension type Mtflow_extension_type_arg__field(int n) implements int {
  int doubled() {
    p('fixture.dart:110:7 Mtflow_extension_type_arg__field.doubled');
    return n + n;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:119:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__field(a);
    final r = m.doubled();
    this.f = r;
  }
}

void flow_extension_type_arg__field() {
  p('fixture.dart:129:6 flow_extension_type_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

extension type Mtflow_extension_type_arg__elem(int n) implements int {
  int doubled() {
    p('fixture.dart:139:7 Mtflow_extension_type_arg__elem.doubled');
    return n + n;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:145:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__elem(a);
  final r = m.doubled();
  return <int>[r];
}

void flow_extension_type_arg__elem() {
  p('fixture.dart:154:6 flow_extension_type_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

extension type Mtctrl_1__call(int n) implements int {
  int doubled() {
    p('fixture.dart:163:7 Mtctrl_1__call.doubled');
    return n + n;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:169:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__call(a);
  final r = m.doubled();
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

extension type Mtctrl_1__generic(int n) implements int {
  int doubled() {
    p('fixture.dart:186:7 Mtctrl_1__generic.doubled');
    return n + n;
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
  final m = Mtctrl_1__generic(a);
  final r = m.doubled();
  return r;
}

extension type Mtctrl_1__closure(int n) implements int {
  int doubled() {
    p('fixture.dart:210:7 Mtctrl_1__closure.doubled');
    return n + n;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:216:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:219:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__closure(a);
    final r = m.doubled();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

extension type Mtctrl_1__iface(int n) implements int {
  int doubled() {
    p('fixture.dart:232:7 Mtctrl_1__iface.doubled');
    return n + n;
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
    final m = Mtctrl_1__iface(a);
    final r = m.doubled();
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

extension type Mtctrl_1__field(int n) implements int {
  int doubled() {
    p('fixture.dart:262:7 Mtctrl_1__field.doubled');
    return n + n;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:271:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__field(a);
    final r = m.doubled();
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

extension type Mtctrl_1__elem(int n) implements int {
  int doubled() {
    p('fixture.dart:291:7 Mtctrl_1__elem.doubled');
    return n + n;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:297:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__elem(a);
  final r = m.doubled();
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:306:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_type_arg__call': flow_extension_type_arg__call, 'flow_extension_type_arg__generic': flow_extension_type_arg__generic, 'flow_extension_type_arg__closure': flow_extension_type_arg__closure, 'flow_extension_type_arg__iface': flow_extension_type_arg__iface, 'flow_extension_type_arg__field': flow_extension_type_arg__field, 'flow_extension_type_arg__elem': flow_extension_type_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
