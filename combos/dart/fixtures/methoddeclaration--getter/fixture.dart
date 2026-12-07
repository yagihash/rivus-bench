import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gtflow_getter_field_result__call {
  int s = 0;
  int get g {
    p('fixture.dart:12:11 Gtflow_getter_field_result__call.g');
    return s;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__call();
  o.s = a;
  final r = o.g;
  sink(r);
}

void flow_getter_field_result__call() {
  p('fixture.dart:28:6 flow_getter_field_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Gtflow_getter_field_result__generic {
  int s = 0;
  int get g {
    p('fixture.dart:36:11 Gtflow_getter_field_result__generic.g');
    return s;
  }
}

void flow_getter_field_result__generic() {
  p('fixture.dart:42:6 flow_getter_field_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__generic();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtflow_getter_field_result__closure {
  int s = 0;
  int get g {
    p('fixture.dart:61:11 Gtflow_getter_field_result__closure.g');
    return s;
  }
}

void flow_getter_field_result__closure() {
  p('fixture.dart:67:6 flow_getter_field_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:70:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__closure();
    o.s = a;
    final r = o.g;
    sink(r);
  };
  ctxCl();
}

class Gtflow_getter_field_result__iface {
  int s = 0;
  int get g {
    p('fixture.dart:84:11 Gtflow_getter_field_result__iface.g');
    return s;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:95:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__iface();
    o.s = a;
    final r = o.g;
    sink(r);
  }
}

void flow_getter_field_result__iface() {
  p('fixture.dart:106:6 flow_getter_field_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Gtflow_getter_field_result__field {
  int s = 0;
  int get g {
    p('fixture.dart:115:11 Gtflow_getter_field_result__field.g');
    return s;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_getter_field_result__field() {
  p('fixture.dart:125:6 flow_getter_field_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__field();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtflow_getter_field_result__elem {
  int s = 0;
  int get g {
    p('fixture.dart:141:11 Gtflow_getter_field_result__elem.g');
    return s;
  }
}

void flow_getter_field_result__elem() {
  p('fixture.dart:147:6 flow_getter_field_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__elem();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtctrl_1__call {
  int s = 0;
  int get g {
    p('fixture.dart:162:11 Gtctrl_1__call.g');
    return s;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:168:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__call();
  o.s = a;
  final r = o.g;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Gtctrl_1__generic {
  int s = 0;
  int get g {
    p('fixture.dart:186:11 Gtctrl_1__generic.g');
    return s;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:192:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:198:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__generic();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtctrl_1__closure {
  int s = 0;
  int get g {
    p('fixture.dart:211:11 Gtctrl_1__closure.g');
    return s;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:217:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:220:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__closure();
    o.s = a;
    final r = o.g;
    sink(r);
  };
  ctxCl();
}

class Gtctrl_1__iface {
  int s = 0;
  int get g {
    p('fixture.dart:234:11 Gtctrl_1__iface.g');
    return s;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:245:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__iface();
    o.s = a;
    final r = o.g;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:256:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Gtctrl_1__field {
  int s = 0;
  int get g {
    p('fixture.dart:265:11 Gtctrl_1__field.g');
    return s;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:275:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__field();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtctrl_1__elem {
  int s = 0;
  int get g {
    p('fixture.dart:291:11 Gtctrl_1__elem.g');
    return s;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:297:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__elem();
  o.s = a;
  final r = o.g;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field_result__call': flow_getter_field_result__call, 'flow_getter_field_result__generic': flow_getter_field_result__generic, 'flow_getter_field_result__closure': flow_getter_field_result__closure, 'flow_getter_field_result__iface': flow_getter_field_result__iface, 'flow_getter_field_result__field': flow_getter_field_result__field, 'flow_getter_field_result__elem': flow_getter_field_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
