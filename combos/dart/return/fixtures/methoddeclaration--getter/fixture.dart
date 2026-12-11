import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gtflow_getter_field_result__call {
  int s = 0;
  int get g {
    p('fixture.dart:15:11 Gtflow_getter_field_result__call.g');
    return s;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__call();
  o.s = a;
  final r = o.g;
  return r;
}

void flow_getter_field_result__call() {
  p('fixture.dart:31:6 flow_getter_field_result__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Gtflow_getter_field_result__generic {
  int s = 0;
  int get g {
    p('fixture.dart:40:11 Gtflow_getter_field_result__generic.g');
    return s;
  }
}

void flow_getter_field_result__generic() {
  p('fixture.dart:46:6 flow_getter_field_result__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:53:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__generic();
  o.s = a;
  final r = o.g;
  return r;
}

class Gtflow_getter_field_result__file {
  int s = 0;
  int get g {
    p('fixture.dart:66:11 Gtflow_getter_field_result__file.g');
    return s;
  }
}

void flow_getter_field_result__file() {
  p('fixture.dart:72:6 flow_getter_field_result__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_getter_field_result__pkg() {
  p('fixture.dart:79:6 flow_getter_field_result__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Gtflow_getter_field_result__closure {
  int s = 0;
  int get g {
    p('fixture.dart:88:11 Gtflow_getter_field_result__closure.g');
    return s;
  }
}

void flow_getter_field_result__closure() {
  p('fixture.dart:94:6 flow_getter_field_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:97:17 func-lit');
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
    p('fixture.dart:112:11 Gtflow_getter_field_result__iface.g');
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
    final o = Gtflow_getter_field_result__iface();
    o.s = a;
    final r = o.g;
    return r;
  }
}

void flow_getter_field_result__iface() {
  p('fixture.dart:134:6 flow_getter_field_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gtflow_getter_field_result__field {
  int s = 0;
  int get g {
    p('fixture.dart:144:11 Gtflow_getter_field_result__field.g');
    return s;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:153:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__field();
    o.s = a;
    final r = o.g;
    this.f = r;
  }
}

void flow_getter_field_result__field() {
  p('fixture.dart:164:6 flow_getter_field_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gtflow_getter_field_result__elem {
  int s = 0;
  int get g {
    p('fixture.dart:175:11 Gtflow_getter_field_result__elem.g');
    return s;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:181:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__elem();
  o.s = a;
  final r = o.g;
  return <int>[r];
}

void flow_getter_field_result__elem() {
  p('fixture.dart:191:6 flow_getter_field_result__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gtctrl_1__call {
  int s = 0;
  int get g {
    p('fixture.dart:201:11 Gtctrl_1__call.g');
    return s;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:207:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__call();
  o.s = a;
  final r = o.g;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:217:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Gtctrl_1__generic {
  int s = 0;
  int get g {
    p('fixture.dart:226:11 Gtctrl_1__generic.g');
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
  final o = Gtctrl_1__generic();
  o.s = a;
  final r = o.g;
  return r;
}

class Gtctrl_1__file {
  int s = 0;
  int get g {
    p('fixture.dart:252:11 Gtctrl_1__file.g');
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

class Gtctrl_1__closure {
  int s = 0;
  int get g {
    p('fixture.dart:274:11 Gtctrl_1__closure.g');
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
    p('fixture.dart:298:11 Gtctrl_1__iface.g');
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
    final o = Gtctrl_1__iface();
    o.s = a;
    final r = o.g;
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

class Gtctrl_1__field {
  int s = 0;
  int get g {
    p('fixture.dart:330:11 Gtctrl_1__field.g');
    return s;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:339:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__field();
    o.s = a;
    final r = o.g;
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

class Gtctrl_1__elem {
  int s = 0;
  int get g {
    p('fixture.dart:361:11 Gtctrl_1__elem.g');
    return s;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:367:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__elem();
  o.s = a;
  final r = o.g;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:377:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gtflow_getter_field_result__mixin {
  int s = 0;
  int get g {
    p('fixture.dart:387:11 Gtflow_getter_field_result__mixin.g');
    return s;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:394:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__mixin();
    o.s = a;
    final r = o.g;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_getter_field_result__mixin() {
  p('fixture.dart:407:6 flow_getter_field_result__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Gtctrl_1__mixin {
  int s = 0;
  int get g {
    p('fixture.dart:417:11 Gtctrl_1__mixin.g');
    return s;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:424:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__mixin();
    o.s = a;
    final r = o.g;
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

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field_result__call': flow_getter_field_result__call, 'flow_getter_field_result__generic': flow_getter_field_result__generic, 'flow_getter_field_result__file': flow_getter_field_result__file, 'flow_getter_field_result__pkg': flow_getter_field_result__pkg, 'flow_getter_field_result__closure': flow_getter_field_result__closure, 'flow_getter_field_result__iface': flow_getter_field_result__iface, 'flow_getter_field_result__field': flow_getter_field_result__field, 'flow_getter_field_result__elem': flow_getter_field_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_getter_field_result__mixin': flow_getter_field_result__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
