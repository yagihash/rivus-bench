import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:12:16 Opflow_operator_receiver_field__call.+');
    return n + o;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__call();
  o.n = a;
  final r = o + b;
  sink(r);
}

void flow_operator_receiver_field__call() {
  p('fixture.dart:29:6 flow_operator_receiver_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Opflow_operator_receiver_field__generic {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:37:16 Opflow_operator_receiver_field__generic.+');
    return n + o;
  }
}

void flow_operator_receiver_field__generic() {
  p('fixture.dart:43:6 flow_operator_receiver_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__generic();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field__closure {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:63:16 Opflow_operator_receiver_field__closure.+');
    return n + o;
  }
}

void flow_operator_receiver_field__closure() {
  p('fixture.dart:69:6 flow_operator_receiver_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:72:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__closure();
    o.n = a;
    final r = o + b;
    sink(r);
  };
  ctxCl();
}

class Opflow_operator_receiver_field__iface {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:87:16 Opflow_operator_receiver_field__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:98:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__iface();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

void flow_operator_receiver_field__iface() {
  p('fixture.dart:110:6 flow_operator_receiver_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Opflow_operator_receiver_field__field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:119:16 Opflow_operator_receiver_field__field.+');
    return n + o;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_operator_receiver_field__field() {
  p('fixture.dart:129:6 flow_operator_receiver_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__field();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field__elem {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:146:16 Opflow_operator_receiver_field__elem.+');
    return n + o;
  }
}

void flow_operator_receiver_field__elem() {
  p('fixture.dart:152:6 flow_operator_receiver_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__elem();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:168:16 Opctrl_1__call.+');
    return n + o;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:174:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__call();
  o.n = a;
  final r = o + b;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:185:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Opctrl_1__generic {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:193:16 Opctrl_1__generic.+');
    return n + o;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:199:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:205:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__generic();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__closure {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:219:16 Opctrl_1__closure.+');
    return n + o;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:225:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:228:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__closure();
    o.n = a;
    final r = o + b;
    sink(r);
  };
  ctxCl();
}

class Opctrl_1__iface {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:243:16 Opctrl_1__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:254:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__iface();
    o.n = a;
    final r = o + b;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:266:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Opctrl_1__field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:275:16 Opctrl_1__field.+');
    return n + o;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:285:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__field();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__elem {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:302:16 Opctrl_1__elem.+');
    return n + o;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:308:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__elem();
  o.n = a;
  final r = o + b;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__call': flow_operator_receiver_field__call, 'flow_operator_receiver_field__generic': flow_operator_receiver_field__generic, 'flow_operator_receiver_field__closure': flow_operator_receiver_field__closure, 'flow_operator_receiver_field__iface': flow_operator_receiver_field__iface, 'flow_operator_receiver_field__field': flow_operator_receiver_field__field, 'flow_operator_receiver_field__elem': flow_operator_receiver_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
