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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:17:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__call(a);
  final r = m.doubled();
  sink(r);
}

void flow_extension_type_arg__call() {
  p('fixture.dart:26:6 flow_extension_type_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

extension type Mtflow_extension_type_arg__generic(int n) implements int {
  int doubled() {
    p('fixture.dart:33:7 Mtflow_extension_type_arg__generic.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__generic() {
  p('fixture.dart:39:6 flow_extension_type_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:45:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__generic(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtflow_extension_type_arg__closure(int n) implements int {
  int doubled() {
    p('fixture.dart:56:7 Mtflow_extension_type_arg__closure.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__closure() {
  p('fixture.dart:62:6 flow_extension_type_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:65:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__closure(a);
    final r = m.doubled();
    sink(r);
  };
  ctxCl();
}

extension type Mtflow_extension_type_arg__iface(int n) implements int {
  int doubled() {
    p('fixture.dart:77:7 Mtflow_extension_type_arg__iface.doubled');
    return n + n;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:88:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__iface(a);
    final r = m.doubled();
    sink(r);
  }
}

void flow_extension_type_arg__iface() {
  p('fixture.dart:98:6 flow_extension_type_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

extension type Mtflow_extension_type_arg__field(int n) implements int {
  int doubled() {
    p('fixture.dart:106:7 Mtflow_extension_type_arg__field.doubled');
    return n + n;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_extension_type_arg__field() {
  p('fixture.dart:116:6 flow_extension_type_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__field(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtflow_extension_type_arg__elem(int n) implements int {
  int doubled() {
    p('fixture.dart:130:7 Mtflow_extension_type_arg__elem.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__elem() {
  p('fixture.dart:136:6 flow_extension_type_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__elem(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_1__call(int n) implements int {
  int doubled() {
    p('fixture.dart:149:7 Mtctrl_1__call.doubled');
    return n + n;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:155:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__call(a);
  final r = m.doubled();
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

extension type Mtctrl_1__generic(int n) implements int {
  int doubled() {
    p('fixture.dart:171:7 Mtctrl_1__generic.doubled');
    return n + n;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:177:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:183:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__generic(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_1__closure(int n) implements int {
  int doubled() {
    p('fixture.dart:194:7 Mtctrl_1__closure.doubled');
    return n + n;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:200:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:203:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__closure(a);
    final r = m.doubled();
    sink(r);
  };
  ctxCl();
}

extension type Mtctrl_1__iface(int n) implements int {
  int doubled() {
    p('fixture.dart:215:7 Mtctrl_1__iface.doubled');
    return n + n;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:226:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__iface(a);
    final r = m.doubled();
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:236:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

extension type Mtctrl_1__field(int n) implements int {
  int doubled() {
    p('fixture.dart:244:7 Mtctrl_1__field.doubled');
    return n + n;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:254:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__field(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_1__elem(int n) implements int {
  int doubled() {
    p('fixture.dart:268:7 Mtctrl_1__elem.doubled');
    return n + n;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:274:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__elem(a);
  final r = m.doubled();
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_type_arg__call': flow_extension_type_arg__call, 'flow_extension_type_arg__generic': flow_extension_type_arg__generic, 'flow_extension_type_arg__closure': flow_extension_type_arg__closure, 'flow_extension_type_arg__iface': flow_extension_type_arg__iface, 'flow_extension_type_arg__field': flow_extension_type_arg__field, 'flow_extension_type_arg__elem': flow_extension_type_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
