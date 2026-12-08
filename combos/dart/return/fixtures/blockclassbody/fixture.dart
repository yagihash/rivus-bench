import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Slotflow_body_field_write_read__call {
  int s = 0;
  int take() {
    p('fixture.dart:12:7 Slotflow_body_field_write_read__call.take');
    return s;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__call();
  o.s = a;
  final r = o.take();
  return r;
}

void flow_body_field_write_read__call() {
  p('fixture.dart:28:6 flow_body_field_write_read__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Slotflow_body_field_write_read__generic {
  int s = 0;
  int take() {
    p('fixture.dart:37:7 Slotflow_body_field_write_read__generic.take');
    return s;
  }
}

void flow_body_field_write_read__generic() {
  p('fixture.dart:43:6 flow_body_field_write_read__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:50:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__generic();
  o.s = a;
  final r = o.take();
  return r;
}

class Slotflow_body_field_write_read__closure {
  int s = 0;
  int take() {
    p('fixture.dart:63:7 Slotflow_body_field_write_read__closure.take');
    return s;
  }
}

void flow_body_field_write_read__closure() {
  p('fixture.dart:69:6 flow_body_field_write_read__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:72:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__closure();
    o.s = a;
    final r = o.take();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Slotflow_body_field_write_read__iface {
  int s = 0;
  int take() {
    p('fixture.dart:87:7 Slotflow_body_field_write_read__iface.take');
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
    final o = Slotflow_body_field_write_read__iface();
    o.s = a;
    final r = o.take();
    return r;
  }
}

void flow_body_field_write_read__iface() {
  p('fixture.dart:109:6 flow_body_field_write_read__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Slotflow_body_field_write_read__field {
  int s = 0;
  int take() {
    p('fixture.dart:119:7 Slotflow_body_field_write_read__field.take');
    return s;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:128:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__field();
    o.s = a;
    final r = o.take();
    this.f = r;
  }
}

void flow_body_field_write_read__field() {
  p('fixture.dart:139:6 flow_body_field_write_read__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Slotflow_body_field_write_read__elem {
  int s = 0;
  int take() {
    p('fixture.dart:150:7 Slotflow_body_field_write_read__elem.take');
    return s;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:156:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__elem();
  o.s = a;
  final r = o.take();
  return <int>[r];
}

void flow_body_field_write_read__elem() {
  p('fixture.dart:166:6 flow_body_field_write_read__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Slotctrl_1__call {
  int s = 0;
  int take() {
    p('fixture.dart:176:7 Slotctrl_1__call.take');
    return s;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:182:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__call();
  o.s = a;
  final r = o.take();
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:192:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Slotctrl_1__generic {
  int s = 0;
  int take() {
    p('fixture.dart:201:7 Slotctrl_1__generic.take');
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
  final o = Slotctrl_1__generic();
  o.s = a;
  final r = o.take();
  return r;
}

class Slotctrl_1__closure {
  int s = 0;
  int take() {
    p('fixture.dart:227:7 Slotctrl_1__closure.take');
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
    final o = Slotctrl_1__closure();
    o.s = a;
    final r = o.take();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Slotctrl_1__iface {
  int s = 0;
  int take() {
    p('fixture.dart:251:7 Slotctrl_1__iface.take');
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
    final o = Slotctrl_1__iface();
    o.s = a;
    final r = o.take();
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

class Slotctrl_1__field {
  int s = 0;
  int take() {
    p('fixture.dart:283:7 Slotctrl_1__field.take');
    return s;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:292:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__field();
    o.s = a;
    final r = o.take();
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

class Slotctrl_1__elem {
  int s = 0;
  int take() {
    p('fixture.dart:314:7 Slotctrl_1__elem.take');
    return s;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:320:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__elem();
  o.s = a;
  final r = o.take();
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:330:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_field_write_read__call': flow_body_field_write_read__call, 'flow_body_field_write_read__generic': flow_body_field_write_read__generic, 'flow_body_field_write_read__closure': flow_body_field_write_read__closure, 'flow_body_field_write_read__iface': flow_body_field_write_read__iface, 'flow_body_field_write_read__field': flow_body_field_write_read__field, 'flow_body_field_write_read__elem': flow_body_field_write_read__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
