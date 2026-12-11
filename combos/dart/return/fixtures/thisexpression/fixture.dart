import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain__call {
  int v = 0;
  Cellflow_this_field_chain__call put(int x) {
    p('fixture.dart:15:35 Cellflow_this_field_chain__call.put');
    this.v = x;
    return this;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:22:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__call();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

void flow_this_field_chain__call() {
  p('fixture.dart:32:6 flow_this_field_chain__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Cellflow_this_field_chain__generic {
  int v = 0;
  Cellflow_this_field_chain__generic put(int x) {
    p('fixture.dart:41:38 Cellflow_this_field_chain__generic.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain__generic() {
  p('fixture.dart:48:6 flow_this_field_chain__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:55:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__generic();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

class Cellflow_this_field_chain__file {
  int v = 0;
  Cellflow_this_field_chain__file put(int x) {
    p('fixture.dart:68:35 Cellflow_this_field_chain__file.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain__file() {
  p('fixture.dart:75:6 flow_this_field_chain__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_this_field_chain__pkg() {
  p('fixture.dart:82:6 flow_this_field_chain__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Cellflow_this_field_chain__closure {
  int v = 0;
  Cellflow_this_field_chain__closure put(int x) {
    p('fixture.dart:91:38 Cellflow_this_field_chain__closure.put');
    this.v = x;
    return this;
  }
}

void flow_this_field_chain__closure() {
  p('fixture.dart:98:6 flow_this_field_chain__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:101:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__closure();
    final d1 = c.put(a);
    final r = d1.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Cellflow_this_field_chain__iface {
  int v = 0;
  Cellflow_this_field_chain__iface put(int x) {
    p('fixture.dart:116:36 Cellflow_this_field_chain__iface.put');
    this.v = x;
    return this;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:128:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__iface();
    final d1 = c.put(a);
    final r = d1.v;
    return r;
  }
}

void flow_this_field_chain__iface() {
  p('fixture.dart:139:6 flow_this_field_chain__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Cellflow_this_field_chain__field {
  int v = 0;
  Cellflow_this_field_chain__field put(int x) {
    p('fixture.dart:149:36 Cellflow_this_field_chain__field.put');
    this.v = x;
    return this;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:159:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__field();
    final d1 = c.put(a);
    final r = d1.v;
    this.f = r;
  }
}

void flow_this_field_chain__field() {
  p('fixture.dart:170:6 flow_this_field_chain__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Cellflow_this_field_chain__elem {
  int v = 0;
  Cellflow_this_field_chain__elem put(int x) {
    p('fixture.dart:181:35 Cellflow_this_field_chain__elem.put');
    this.v = x;
    return this;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:188:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__elem();
  final d1 = c.put(a);
  final r = d1.v;
  return <int>[r];
}

void flow_this_field_chain__elem() {
  p('fixture.dart:198:6 flow_this_field_chain__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Cellctrl_1__call {
  int v = 0;
  Cellctrl_1__call put(int x) {
    p('fixture.dart:208:20 Cellctrl_1__call.put');
    this.v = x;
    return this;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:215:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__call();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:225:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Cellctrl_1__generic {
  int v = 0;
  Cellctrl_1__generic put(int x) {
    p('fixture.dart:234:23 Cellctrl_1__generic.put');
    this.v = x;
    return this;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:241:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:248:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__generic();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

class Cellctrl_1__file {
  int v = 0;
  Cellctrl_1__file put(int x) {
    p('fixture.dart:261:20 Cellctrl_1__file.put');
    this.v = x;
    return this;
  }
}

void ctrl_1__file() {
  p('fixture.dart:268:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:275:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Cellctrl_1__closure {
  int v = 0;
  Cellctrl_1__closure put(int x) {
    p('fixture.dart:284:23 Cellctrl_1__closure.put');
    this.v = x;
    return this;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:291:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:294:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__closure();
    final d1 = c.put(a);
    final r = d1.v;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Cellctrl_1__iface {
  int v = 0;
  Cellctrl_1__iface put(int x) {
    p('fixture.dart:309:21 Cellctrl_1__iface.put');
    this.v = x;
    return this;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:321:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__iface();
    final d1 = c.put(a);
    final r = d1.v;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:332:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Cellctrl_1__field {
  int v = 0;
  Cellctrl_1__field put(int x) {
    p('fixture.dart:342:21 Cellctrl_1__field.put');
    this.v = x;
    return this;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:352:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__field();
    final d1 = c.put(a);
    final r = d1.v;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:363:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Cellctrl_1__elem {
  int v = 0;
  Cellctrl_1__elem put(int x) {
    p('fixture.dart:374:20 Cellctrl_1__elem.put');
    this.v = x;
    return this;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:381:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__elem();
  final d1 = c.put(a);
  final r = d1.v;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:391:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Cellflow_this_field_chain__mixin {
  int v = 0;
  Cellflow_this_field_chain__mixin put(int x) {
    p('fixture.dart:401:36 Cellflow_this_field_chain__mixin.put');
    this.v = x;
    return this;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:409:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__mixin();
    final d1 = c.put(a);
    final r = d1.v;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_this_field_chain__mixin() {
  p('fixture.dart:422:6 flow_this_field_chain__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Cellctrl_1__mixin {
  int v = 0;
  Cellctrl_1__mixin put(int x) {
    p('fixture.dart:432:21 Cellctrl_1__mixin.put');
    this.v = x;
    return this;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:440:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__mixin();
    final d1 = c.put(a);
    final r = d1.v;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:453:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain__call': flow_this_field_chain__call, 'flow_this_field_chain__generic': flow_this_field_chain__generic, 'flow_this_field_chain__file': flow_this_field_chain__file, 'flow_this_field_chain__pkg': flow_this_field_chain__pkg, 'flow_this_field_chain__closure': flow_this_field_chain__closure, 'flow_this_field_chain__iface': flow_this_field_chain__iface, 'flow_this_field_chain__field': flow_this_field_chain__field, 'flow_this_field_chain__elem': flow_this_field_chain__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_this_field_chain__mixin': flow_this_field_chain__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
