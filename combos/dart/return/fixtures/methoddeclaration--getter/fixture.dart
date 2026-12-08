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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__call();
  o.s = a;
  final r = o.g;
  return r;
}

void flow_getter_field_result__call() {
  p('fixture.dart:28:6 flow_getter_field_result__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Gtflow_getter_field_result__generic {
  int s = 0;
  int get g {
    p('fixture.dart:37:11 Gtflow_getter_field_result__generic.g');
    return s;
  }
}

void flow_getter_field_result__generic() {
  p('fixture.dart:43:6 flow_getter_field_result__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:50:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__generic();
  o.s = a;
  final r = o.g;
  return r;
}

class Gtflow_getter_field_result__closure {
  int s = 0;
  int get g {
    p('fixture.dart:63:11 Gtflow_getter_field_result__closure.g');
    return s;
  }
}

void flow_getter_field_result__closure() {
  p('fixture.dart:69:6 flow_getter_field_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:72:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__closure();
    o.s = a;
    final r = o.g;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gtflow_getter_field_result__iface {
  int s = 0;
  int get g {
    p('fixture.dart:87:11 Gtflow_getter_field_result__iface.g');
    return s;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:98:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__iface();
    o.s = a;
    final r = o.g;
    return r;
  }
}

void flow_getter_field_result__iface() {
  p('fixture.dart:109:6 flow_getter_field_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gtflow_getter_field_result__field {
  int s = 0;
  int get g {
    p('fixture.dart:119:11 Gtflow_getter_field_result__field.g');
    return s;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:128:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__field();
    o.s = a;
    final r = o.g;
    this.f = r;
  }
}

void flow_getter_field_result__field() {
  p('fixture.dart:139:6 flow_getter_field_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gtflow_getter_field_result__elem {
  int s = 0;
  int get g {
    p('fixture.dart:150:11 Gtflow_getter_field_result__elem.g');
    return s;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:156:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__elem();
  o.s = a;
  final r = o.g;
  return <int>[r];
}

void flow_getter_field_result__elem() {
  p('fixture.dart:166:6 flow_getter_field_result__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gtctrl_1__call {
  int s = 0;
  int get g {
    p('fixture.dart:176:11 Gtctrl_1__call.g');
    return s;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:182:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__call();
  o.s = a;
  final r = o.g;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:192:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Gtctrl_1__generic {
  int s = 0;
  int get g {
    p('fixture.dart:201:11 Gtctrl_1__generic.g');
    return s;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:207:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:214:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__generic();
  o.s = a;
  final r = o.g;
  return r;
}

class Gtctrl_1__closure {
  int s = 0;
  int get g {
    p('fixture.dart:227:11 Gtctrl_1__closure.g');
    return s;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:233:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:236:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__closure();
    o.s = a;
    final r = o.g;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gtctrl_1__iface {
  int s = 0;
  int get g {
    p('fixture.dart:251:11 Gtctrl_1__iface.g');
    return s;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:262:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__iface();
    o.s = a;
    final r = o.g;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:273:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gtctrl_1__field {
  int s = 0;
  int get g {
    p('fixture.dart:283:11 Gtctrl_1__field.g');
    return s;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:292:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__field();
    o.s = a;
    final r = o.g;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:303:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gtctrl_1__elem {
  int s = 0;
  int get g {
    p('fixture.dart:314:11 Gtctrl_1__elem.g');
    return s;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:320:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__elem();
  o.s = a;
  final r = o.g;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:330:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field_result__call': flow_getter_field_result__call, 'flow_getter_field_result__generic': flow_getter_field_result__generic, 'flow_getter_field_result__closure': flow_getter_field_result__closure, 'flow_getter_field_result__iface': flow_getter_field_result__iface, 'flow_getter_field_result__field': flow_getter_field_result__field, 'flow_getter_field_result__elem': flow_getter_field_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
