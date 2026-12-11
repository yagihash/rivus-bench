import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_extension_method_arg__call {
  int v = 0;
}

extension BxExtflow_extension_method_arg__call on Bxflow_extension_method_arg__call {
  int add(int by) {
    p('fixture.dart:18:7 BxExtflow_extension_method_arg__call.add');
    return v + by;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:24:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__call();
  final r = b.add(a);
  return r;
}

void flow_extension_method_arg__call() {
  p('fixture.dart:33:6 flow_extension_method_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bxflow_extension_method_arg__generic {
  int v = 0;
}

extension BxExtflow_extension_method_arg__generic on Bxflow_extension_method_arg__generic {
  int add(int by) {
    p('fixture.dart:45:7 BxExtflow_extension_method_arg__generic.add');
    return v + by;
  }
}

void flow_extension_method_arg__generic() {
  p('fixture.dart:51:6 flow_extension_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:58:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__generic();
  final r = b.add(a);
  return r;
}

class Bxflow_extension_method_arg__file {
  int v = 0;
}

extension BxExtflow_extension_method_arg__file on Bxflow_extension_method_arg__file {
  int add(int by) {
    p('fixture.dart:73:7 BxExtflow_extension_method_arg__file.add');
    return v + by;
  }
}

void flow_extension_method_arg__file() {
  p('fixture.dart:79:6 flow_extension_method_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_extension_method_arg__pkg() {
  p('fixture.dart:86:6 flow_extension_method_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Bxflow_extension_method_arg__closure {
  int v = 0;
}

extension BxExtflow_extension_method_arg__closure on Bxflow_extension_method_arg__closure {
  int add(int by) {
    p('fixture.dart:98:7 BxExtflow_extension_method_arg__closure.add');
    return v + by;
  }
}

void flow_extension_method_arg__closure() {
  p('fixture.dart:104:6 flow_extension_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:107:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__closure();
    final r = b.add(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxflow_extension_method_arg__iface {
  int v = 0;
}

extension BxExtflow_extension_method_arg__iface on Bxflow_extension_method_arg__iface {
  int add(int by) {
    p('fixture.dart:124:7 BxExtflow_extension_method_arg__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:135:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__iface();
    final r = b.add(a);
    return r;
  }
}

void flow_extension_method_arg__iface() {
  p('fixture.dart:145:6 flow_extension_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxflow_extension_method_arg__field {
  int v = 0;
}

extension BxExtflow_extension_method_arg__field on Bxflow_extension_method_arg__field {
  int add(int by) {
    p('fixture.dart:158:7 BxExtflow_extension_method_arg__field.add');
    return v + by;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:167:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__field();
    final r = b.add(a);
    this.f = r;
  }
}

void flow_extension_method_arg__field() {
  p('fixture.dart:177:6 flow_extension_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxflow_extension_method_arg__elem {
  int v = 0;
}

extension BxExtflow_extension_method_arg__elem on Bxflow_extension_method_arg__elem {
  int add(int by) {
    p('fixture.dart:191:7 BxExtflow_extension_method_arg__elem.add');
    return v + by;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:197:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__elem();
  final r = b.add(a);
  return <int>[r];
}

void flow_extension_method_arg__elem() {
  p('fixture.dart:206:6 flow_extension_method_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxctrl_1__call {
  int v = 0;
}

extension BxExtctrl_1__call on Bxctrl_1__call {
  int add(int by) {
    p('fixture.dart:219:7 BxExtctrl_1__call.add');
    return v + by;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:225:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__call();
  final r = b.add(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:234:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__generic {
  int v = 0;
}

extension BxExtctrl_1__generic on Bxctrl_1__generic {
  int add(int by) {
    p('fixture.dart:246:7 BxExtctrl_1__generic.add');
    return v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:252:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:259:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__generic();
  final r = b.add(a);
  return r;
}

class Bxctrl_1__file {
  int v = 0;
}

extension BxExtctrl_1__file on Bxctrl_1__file {
  int add(int by) {
    p('fixture.dart:274:7 BxExtctrl_1__file.add');
    return v + by;
  }
}

void ctrl_1__file() {
  p('fixture.dart:280:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:287:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__closure {
  int v = 0;
}

extension BxExtctrl_1__closure on Bxctrl_1__closure {
  int add(int by) {
    p('fixture.dart:299:7 BxExtctrl_1__closure.add');
    return v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:305:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:308:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__closure();
    final r = b.add(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bxctrl_1__iface {
  int v = 0;
}

extension BxExtctrl_1__iface on Bxctrl_1__iface {
  int add(int by) {
    p('fixture.dart:325:7 BxExtctrl_1__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:336:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__iface();
    final r = b.add(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:346:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bxctrl_1__field {
  int v = 0;
}

extension BxExtctrl_1__field on Bxctrl_1__field {
  int add(int by) {
    p('fixture.dart:359:7 BxExtctrl_1__field.add');
    return v + by;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:368:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__field();
    final r = b.add(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:378:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bxctrl_1__elem {
  int v = 0;
}

extension BxExtctrl_1__elem on Bxctrl_1__elem {
  int add(int by) {
    p('fixture.dart:392:7 BxExtctrl_1__elem.add');
    return v + by;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:398:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__elem();
  final r = b.add(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:407:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bxflow_extension_method_arg__mixin {
  int v = 0;
}

extension BxExtflow_extension_method_arg__mixin on Bxflow_extension_method_arg__mixin {
  int add(int by) {
    p('fixture.dart:420:7 BxExtflow_extension_method_arg__mixin.add');
    return v + by;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:427:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__mixin();
    final r = b.add(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_extension_method_arg__mixin() {
  p('fixture.dart:439:6 flow_extension_method_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Bxctrl_1__mixin {
  int v = 0;
}

extension BxExtctrl_1__mixin on Bxctrl_1__mixin {
  int add(int by) {
    p('fixture.dart:452:7 BxExtctrl_1__mixin.add');
    return v + by;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:459:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__mixin();
    final r = b.add(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:471:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg__call': flow_extension_method_arg__call, 'flow_extension_method_arg__generic': flow_extension_method_arg__generic, 'flow_extension_method_arg__file': flow_extension_method_arg__file, 'flow_extension_method_arg__pkg': flow_extension_method_arg__pkg, 'flow_extension_method_arg__closure': flow_extension_method_arg__closure, 'flow_extension_method_arg__iface': flow_extension_method_arg__iface, 'flow_extension_method_arg__field': flow_extension_method_arg__field, 'flow_extension_method_arg__elem': flow_extension_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extension_method_arg__mixin': flow_extension_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
