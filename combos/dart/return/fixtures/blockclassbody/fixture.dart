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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__call();
  o.s = a;
  final r = o.take();
  return r;
}

void flow_body_field_write_read__call() {
  p('fixture.dart:31:6 flow_body_field_write_read__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Slotflow_body_field_write_read__generic {
  int s = 0;
  int take() {
    p('fixture.dart:40:7 Slotflow_body_field_write_read__generic.take');
    return s;
  }
}

void flow_body_field_write_read__generic() {
  p('fixture.dart:46:6 flow_body_field_write_read__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__generic();
  o.s = a;
  final r = o.take();
  return r;
}

class Slotflow_body_field_write_read__file {
  int s = 0;
  int take() {
    p('fixture.dart:66:7 Slotflow_body_field_write_read__file.take');
    return s;
  }
}

void flow_body_field_write_read__file() {
  p('fixture.dart:72:6 flow_body_field_write_read__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_body_field_write_read__pkg() {
  p('fixture.dart:79:6 flow_body_field_write_read__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Slotflow_body_field_write_read__closure {
  int s = 0;
  int take() {
    p('fixture.dart:88:7 Slotflow_body_field_write_read__closure.take');
    return s;
  }
}

void flow_body_field_write_read__closure() {
  p('fixture.dart:94:6 flow_body_field_write_read__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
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
    p('fixture.dart:112:7 Slotflow_body_field_write_read__iface.take');
    return s;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:123:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__iface();
    o.s = a;
    final r = o.take();
    return r;
  }
}

void flow_body_field_write_read__iface() {
  p('fixture.dart:134:6 flow_body_field_write_read__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Slotflow_body_field_write_read__field {
  int s = 0;
  int take() {
    p('fixture.dart:144:7 Slotflow_body_field_write_read__field.take');
    return s;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:153:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__field();
    o.s = a;
    final r = o.take();
    this.f = r;
  }
}

void flow_body_field_write_read__field() {
  p('fixture.dart:164:6 flow_body_field_write_read__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Slotflow_body_field_write_read__elem {
  int s = 0;
  int take() {
    p('fixture.dart:175:7 Slotflow_body_field_write_read__elem.take');
    return s;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:181:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__elem();
  o.s = a;
  final r = o.take();
  return <int>[r];
}

void flow_body_field_write_read__elem() {
  p('fixture.dart:191:6 flow_body_field_write_read__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Slotctrl_1__call {
  int s = 0;
  int take() {
    p('fixture.dart:201:7 Slotctrl_1__call.take');
    return s;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:207:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__call();
  o.s = a;
  final r = o.take();
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:217:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Slotctrl_1__generic {
  int s = 0;
  int take() {
    p('fixture.dart:226:7 Slotctrl_1__generic.take');
    return s;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:232:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:239:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__generic();
  o.s = a;
  final r = o.take();
  return r;
}

class Slotctrl_1__file {
  int s = 0;
  int take() {
    p('fixture.dart:252:7 Slotctrl_1__file.take');
    return s;
  }
}

void ctrl_1__file() {
  p('fixture.dart:258:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:265:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Slotctrl_1__closure {
  int s = 0;
  int take() {
    p('fixture.dart:274:7 Slotctrl_1__closure.take');
    return s;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:280:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:283:17 func-lit');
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
    p('fixture.dart:298:7 Slotctrl_1__iface.take');
    return s;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:309:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__iface();
    o.s = a;
    final r = o.take();
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:320:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Slotctrl_1__field {
  int s = 0;
  int take() {
    p('fixture.dart:330:7 Slotctrl_1__field.take');
    return s;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:339:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__field();
    o.s = a;
    final r = o.take();
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:350:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Slotctrl_1__elem {
  int s = 0;
  int take() {
    p('fixture.dart:361:7 Slotctrl_1__elem.take');
    return s;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:367:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__elem();
  o.s = a;
  final r = o.take();
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:377:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Slotflow_body_field_write_read__mixin {
  int s = 0;
  int take() {
    p('fixture.dart:387:7 Slotflow_body_field_write_read__mixin.take');
    return s;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:394:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__mixin();
    o.s = a;
    final r = o.take();
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_body_field_write_read__mixin() {
  p('fixture.dart:407:6 flow_body_field_write_read__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Slotctrl_1__mixin {
  int s = 0;
  int take() {
    p('fixture.dart:417:7 Slotctrl_1__mixin.take');
    return s;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:424:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__mixin();
    o.s = a;
    final r = o.take();
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:437:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_field_write_read__call': flow_body_field_write_read__call, 'flow_body_field_write_read__generic': flow_body_field_write_read__generic, 'flow_body_field_write_read__file': flow_body_field_write_read__file, 'flow_body_field_write_read__pkg': flow_body_field_write_read__pkg, 'flow_body_field_write_read__closure': flow_body_field_write_read__closure, 'flow_body_field_write_read__iface': flow_body_field_write_read__iface, 'flow_body_field_write_read__field': flow_body_field_write_read__field, 'flow_body_field_write_read__elem': flow_body_field_write_read__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_body_field_write_read__mixin': flow_body_field_write_read__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
