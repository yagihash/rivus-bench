import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Slotflow_body_field_write_read__call {
  int s = 0;
  int take() {
    p('fixture.dart:15:7 Slotflow_body_field_write_read__call.take');
    return s;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__call();
  o.s = a;
  final r = o.take();
  sink(r);
}

void flow_body_field_write_read__call() {
  p('fixture.dart:31:6 flow_body_field_write_read__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Slotflow_body_field_write_read__generic {
  int s = 0;
  int take() {
    p('fixture.dart:39:7 Slotflow_body_field_write_read__generic.take');
    return s;
  }
}

void flow_body_field_write_read__generic() {
  p('fixture.dart:45:6 flow_body_field_write_read__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:51:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__generic();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotflow_body_field_write_read__file {
  int s = 0;
  int take() {
    p('fixture.dart:64:7 Slotflow_body_field_write_read__file.take');
    return s;
  }
}

void flow_body_field_write_read__file() {
  p('fixture.dart:70:6 flow_body_field_write_read__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_body_field_write_read__pkg() {
  p('fixture.dart:76:6 flow_body_field_write_read__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Slotflow_body_field_write_read__closure {
  int s = 0;
  int take() {
    p('fixture.dart:84:7 Slotflow_body_field_write_read__closure.take');
    return s;
  }
}

void flow_body_field_write_read__closure() {
  p('fixture.dart:90:6 flow_body_field_write_read__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:93:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__closure();
    o.s = a;
    final r = o.take();
    sink(r);
  };
  ctxCl();
}

class Slotflow_body_field_write_read__iface {
  int s = 0;
  int take() {
    p('fixture.dart:107:7 Slotflow_body_field_write_read__iface.take');
    return s;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:118:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__iface();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

void flow_body_field_write_read__iface() {
  p('fixture.dart:129:6 flow_body_field_write_read__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Slotflow_body_field_write_read__field {
  int s = 0;
  int take() {
    p('fixture.dart:138:7 Slotflow_body_field_write_read__field.take');
    return s;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_body_field_write_read__field() {
  p('fixture.dart:148:6 flow_body_field_write_read__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotflow_body_field_write_read__elem {
  int s = 0;
  int take() {
    p('fixture.dart:164:7 Slotflow_body_field_write_read__elem.take');
    return s;
  }
}

void flow_body_field_write_read__elem() {
  p('fixture.dart:170:6 flow_body_field_write_read__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__elem();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1__call {
  int s = 0;
  int take() {
    p('fixture.dart:185:7 Slotctrl_1__call.take');
    return s;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:191:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__call();
  o.s = a;
  final r = o.take();
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:201:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Slotctrl_1__generic {
  int s = 0;
  int take() {
    p('fixture.dart:209:7 Slotctrl_1__generic.take');
    return s;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:215:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:221:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__generic();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1__file {
  int s = 0;
  int take() {
    p('fixture.dart:234:7 Slotctrl_1__file.take');
    return s;
  }
}

void ctrl_1__file() {
  p('fixture.dart:240:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:246:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Slotctrl_1__closure {
  int s = 0;
  int take() {
    p('fixture.dart:254:7 Slotctrl_1__closure.take');
    return s;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:260:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:263:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__closure();
    o.s = a;
    final r = o.take();
    sink(r);
  };
  ctxCl();
}

class Slotctrl_1__iface {
  int s = 0;
  int take() {
    p('fixture.dart:277:7 Slotctrl_1__iface.take');
    return s;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:288:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__iface();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:299:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Slotctrl_1__field {
  int s = 0;
  int take() {
    p('fixture.dart:308:7 Slotctrl_1__field.take');
    return s;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:318:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__field();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1__elem {
  int s = 0;
  int take() {
    p('fixture.dart:334:7 Slotctrl_1__elem.take');
    return s;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:340:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__elem();
  o.s = a;
  final r = o.take();
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_field_write_read__call': flow_body_field_write_read__call, 'flow_body_field_write_read__generic': flow_body_field_write_read__generic, 'flow_body_field_write_read__file': flow_body_field_write_read__file, 'flow_body_field_write_read__pkg': flow_body_field_write_read__pkg, 'flow_body_field_write_read__closure': flow_body_field_write_read__closure, 'flow_body_field_write_read__iface': flow_body_field_write_read__iface, 'flow_body_field_write_read__field': flow_body_field_write_read__field, 'flow_body_field_write_read__elem': flow_body_field_write_read__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
