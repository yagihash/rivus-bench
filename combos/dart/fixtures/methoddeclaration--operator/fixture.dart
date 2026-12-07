import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:15:16 Opflow_operator_receiver_field__call.+');
    return n + o;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__call();
  o.n = a;
  final r = o + b;
  sink(r);
}

void flow_operator_receiver_field__call() {
  p('fixture.dart:32:6 flow_operator_receiver_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Opflow_operator_receiver_field__generic {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:40:16 Opflow_operator_receiver_field__generic.+');
    return n + o;
  }
}

void flow_operator_receiver_field__generic() {
  p('fixture.dart:46:6 flow_operator_receiver_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__generic();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field__file {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:66:16 Opflow_operator_receiver_field__file.+');
    return n + o;
  }
}

void flow_operator_receiver_field__file() {
  p('fixture.dart:72:6 flow_operator_receiver_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_operator_receiver_field__pkg() {
  p('fixture.dart:78:6 flow_operator_receiver_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Opflow_operator_receiver_field__closure {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:86:16 Opflow_operator_receiver_field__closure.+');
    return n + o;
  }
}

void flow_operator_receiver_field__closure() {
  p('fixture.dart:92:6 flow_operator_receiver_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:95:17 func-lit');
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
    p('fixture.dart:110:16 Opflow_operator_receiver_field__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:121:8 CtxImplE.run');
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
  p('fixture.dart:133:6 flow_operator_receiver_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Opflow_operator_receiver_field__field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:142:16 Opflow_operator_receiver_field__field.+');
    return n + o;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_operator_receiver_field__field() {
  p('fixture.dart:152:6 flow_operator_receiver_field__field');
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
    p('fixture.dart:169:16 Opflow_operator_receiver_field__elem.+');
    return n + o;
  }
}

void flow_operator_receiver_field__elem() {
  p('fixture.dart:175:6 flow_operator_receiver_field__elem');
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
    p('fixture.dart:191:16 Opctrl_1__call.+');
    return n + o;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:197:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__call();
  o.n = a;
  final r = o + b;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:208:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Opctrl_1__generic {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:216:16 Opctrl_1__generic.+');
    return n + o;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:222:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:228:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__generic();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__file {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:242:16 Opctrl_1__file.+');
    return n + o;
  }
}

void ctrl_1__file() {
  p('fixture.dart:248:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:254:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Opctrl_1__closure {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:262:16 Opctrl_1__closure.+');
    return n + o;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:268:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:271:17 func-lit');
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
    p('fixture.dart:286:16 Opctrl_1__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:297:8 CtxImplC.run');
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
  p('fixture.dart:309:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Opctrl_1__field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:318:16 Opctrl_1__field.+');
    return n + o;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:328:6 ctrl_1__field');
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
    p('fixture.dart:345:16 Opctrl_1__elem.+');
    return n + o;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:351:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__call': flow_operator_receiver_field__call, 'flow_operator_receiver_field__generic': flow_operator_receiver_field__generic, 'flow_operator_receiver_field__file': flow_operator_receiver_field__file, 'flow_operator_receiver_field__pkg': flow_operator_receiver_field__pkg, 'flow_operator_receiver_field__closure': flow_operator_receiver_field__closure, 'flow_operator_receiver_field__iface': flow_operator_receiver_field__iface, 'flow_operator_receiver_field__field': flow_operator_receiver_field__field, 'flow_operator_receiver_field__elem': flow_operator_receiver_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
