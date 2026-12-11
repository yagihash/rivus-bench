import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Eoflow_extension_override_getter__call {
  int v = 0;
}

extension EoExtflow_extension_override_getter__call on Eoflow_extension_override_getter__call {
  int get peek {
    p('fixture.dart:18:11 EoExtflow_extension_override_getter__call.peek');
    return v;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:24:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__call();
  b.v = a;
  final r = EoExtflow_extension_override_getter__call(b).peek;
  return r;
}

void flow_extension_override_getter__call() {
  p('fixture.dart:34:6 flow_extension_override_getter__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Eoflow_extension_override_getter__generic {
  int v = 0;
}

extension EoExtflow_extension_override_getter__generic on Eoflow_extension_override_getter__generic {
  int get peek {
    p('fixture.dart:46:11 EoExtflow_extension_override_getter__generic.peek');
    return v;
  }
}

void flow_extension_override_getter__generic() {
  p('fixture.dart:52:6 flow_extension_override_getter__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__generic();
  b.v = a;
  final r = EoExtflow_extension_override_getter__generic(b).peek;
  return r;
}

class Eoflow_extension_override_getter__file {
  int v = 0;
}

extension EoExtflow_extension_override_getter__file on Eoflow_extension_override_getter__file {
  int get peek {
    p('fixture.dart:75:11 EoExtflow_extension_override_getter__file.peek');
    return v;
  }
}

void flow_extension_override_getter__file() {
  p('fixture.dart:81:6 flow_extension_override_getter__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_extension_override_getter__pkg() {
  p('fixture.dart:88:6 flow_extension_override_getter__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Eoflow_extension_override_getter__closure {
  int v = 0;
}

extension EoExtflow_extension_override_getter__closure on Eoflow_extension_override_getter__closure {
  int get peek {
    p('fixture.dart:100:11 EoExtflow_extension_override_getter__closure.peek');
    return v;
  }
}

void flow_extension_override_getter__closure() {
  p('fixture.dart:106:6 flow_extension_override_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__closure();
    b.v = a;
    final r = EoExtflow_extension_override_getter__closure(b).peek;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Eoflow_extension_override_getter__iface {
  int v = 0;
}

extension EoExtflow_extension_override_getter__iface on Eoflow_extension_override_getter__iface {
  int get peek {
    p('fixture.dart:127:11 EoExtflow_extension_override_getter__iface.peek');
    return v;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:138:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__iface();
    b.v = a;
    final r = EoExtflow_extension_override_getter__iface(b).peek;
    return r;
  }
}

void flow_extension_override_getter__iface() {
  p('fixture.dart:149:6 flow_extension_override_getter__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Eoflow_extension_override_getter__field {
  int v = 0;
}

extension EoExtflow_extension_override_getter__field on Eoflow_extension_override_getter__field {
  int get peek {
    p('fixture.dart:162:11 EoExtflow_extension_override_getter__field.peek');
    return v;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:171:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__field();
    b.v = a;
    final r = EoExtflow_extension_override_getter__field(b).peek;
    this.f = r;
  }
}

void flow_extension_override_getter__field() {
  p('fixture.dart:182:6 flow_extension_override_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Eoflow_extension_override_getter__elem {
  int v = 0;
}

extension EoExtflow_extension_override_getter__elem on Eoflow_extension_override_getter__elem {
  int get peek {
    p('fixture.dart:196:11 EoExtflow_extension_override_getter__elem.peek');
    return v;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:202:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__elem();
  b.v = a;
  final r = EoExtflow_extension_override_getter__elem(b).peek;
  return <int>[r];
}

void flow_extension_override_getter__elem() {
  p('fixture.dart:212:6 flow_extension_override_getter__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Eoctrl_1__call {
  int v = 0;
}

extension EoExtctrl_1__call on Eoctrl_1__call {
  int get peek {
    p('fixture.dart:225:11 EoExtctrl_1__call.peek');
    return v;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:231:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__call();
  b.v = a;
  final r = EoExtctrl_1__call(b).peek;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:241:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Eoctrl_1__generic {
  int v = 0;
}

extension EoExtctrl_1__generic on Eoctrl_1__generic {
  int get peek {
    p('fixture.dart:253:11 EoExtctrl_1__generic.peek');
    return v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:259:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:266:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__generic();
  b.v = a;
  final r = EoExtctrl_1__generic(b).peek;
  return r;
}

class Eoctrl_1__file {
  int v = 0;
}

extension EoExtctrl_1__file on Eoctrl_1__file {
  int get peek {
    p('fixture.dart:282:11 EoExtctrl_1__file.peek');
    return v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:288:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:295:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Eoctrl_1__closure {
  int v = 0;
}

extension EoExtctrl_1__closure on Eoctrl_1__closure {
  int get peek {
    p('fixture.dart:307:11 EoExtctrl_1__closure.peek');
    return v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:313:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:316:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__closure();
    b.v = a;
    final r = EoExtctrl_1__closure(b).peek;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Eoctrl_1__iface {
  int v = 0;
}

extension EoExtctrl_1__iface on Eoctrl_1__iface {
  int get peek {
    p('fixture.dart:334:11 EoExtctrl_1__iface.peek');
    return v;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:345:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__iface();
    b.v = a;
    final r = EoExtctrl_1__iface(b).peek;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:356:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Eoctrl_1__field {
  int v = 0;
}

extension EoExtctrl_1__field on Eoctrl_1__field {
  int get peek {
    p('fixture.dart:369:11 EoExtctrl_1__field.peek');
    return v;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:378:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__field();
    b.v = a;
    final r = EoExtctrl_1__field(b).peek;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:389:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Eoctrl_1__elem {
  int v = 0;
}

extension EoExtctrl_1__elem on Eoctrl_1__elem {
  int get peek {
    p('fixture.dart:403:11 EoExtctrl_1__elem.peek');
    return v;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:409:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__elem();
  b.v = a;
  final r = EoExtctrl_1__elem(b).peek;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:419:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Eoflow_extension_override_getter__mixin {
  int v = 0;
}

extension EoExtflow_extension_override_getter__mixin on Eoflow_extension_override_getter__mixin {
  int get peek {
    p('fixture.dart:432:11 EoExtflow_extension_override_getter__mixin.peek');
    return v;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:439:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__mixin();
    b.v = a;
    final r = EoExtflow_extension_override_getter__mixin(b).peek;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_extension_override_getter__mixin() {
  p('fixture.dart:452:6 flow_extension_override_getter__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Eoctrl_1__mixin {
  int v = 0;
}

extension EoExtctrl_1__mixin on Eoctrl_1__mixin {
  int get peek {
    p('fixture.dart:465:11 EoExtctrl_1__mixin.peek');
    return v;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:472:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__mixin();
    b.v = a;
    final r = EoExtctrl_1__mixin(b).peek;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:485:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter__call': flow_extension_override_getter__call, 'flow_extension_override_getter__generic': flow_extension_override_getter__generic, 'flow_extension_override_getter__file': flow_extension_override_getter__file, 'flow_extension_override_getter__pkg': flow_extension_override_getter__pkg, 'flow_extension_override_getter__closure': flow_extension_override_getter__closure, 'flow_extension_override_getter__iface': flow_extension_override_getter__iface, 'flow_extension_override_getter__field': flow_extension_override_getter__field, 'flow_extension_override_getter__elem': flow_extension_override_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extension_override_getter__mixin': flow_extension_override_getter__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
