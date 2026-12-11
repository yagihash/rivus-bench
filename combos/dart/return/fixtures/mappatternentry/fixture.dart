import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallE');
  var ctxRes = 0;
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

void flow_mapentry_value__call() {
  p('fixture.dart:24:6 flow_mapentry_value__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_mapentry_value__generic() {
  p('fixture.dart:31:6 flow_mapentry_value__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:5 ctxGenE');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

void flow_mapentry_value__file() {
  p('fixture.dart:50:6 flow_mapentry_value__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_mapentry_value__pkg() {
  p('fixture.dart:57:6 flow_mapentry_value__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_mapentry_value__closure() {
  p('fixture.dart:64:6 flow_mapentry_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    var ctxRes = 0;
    final m = {1: 10, 2: ctxSrc};
    final u = 30;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    return ctxRes;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:86:7 CtxImplE.run');
    var ctxRes = 0;
    final m = {1: 10, 2: ctxSrc};
    final u = 30;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

void flow_mapentry_value__iface() {
  p('fixture.dart:98:6 flow_mapentry_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxE.run');
    var ctxRes = 0;
    final m = {1: 10, 2: ctxSrc};
    final u = 30;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    this.f = ctxRes;
  }
}

void flow_mapentry_value__field() {
  p('fixture.dart:121:6 flow_mapentry_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:130:11 ctxElemE');
  var ctxRes = 0;
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return <int>[ctxRes];
}

void flow_mapentry_value__elem() {
  p('fixture.dart:141:6 flow_mapentry_value__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:149:5 ctxCallC');
  var ctxRes = 0;
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

void ctrl_1__call() {
  p('fixture.dart:160:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:167:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:174:5 ctxGenC');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

void ctrl_1__file() {
  p('fixture.dart:186:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:193:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:200:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:203:17 func-lit');
    var ctxRes = 0;
    final m = {1: 10, 2: 20};
    final u = ctxSrc;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    return ctxRes;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:222:7 CtxImplC.run');
    var ctxRes = 0;
    final m = {1: 10, 2: 20};
    final u = ctxSrc;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:234:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:245:8 CtxBoxC.run');
    var ctxRes = 0;
    final m = {1: 10, 2: 20};
    final u = ctxSrc;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    this.f = ctxRes;
  }
}

void ctrl_1__field() {
  p('fixture.dart:257:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:266:11 ctxElemC');
  var ctxRes = 0;
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return <int>[ctxRes];
}

void ctrl_1__elem() {
  p('fixture.dart:277:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:286:7 CtxMixinE.run');
    var ctxRes = 0;
    final m = {1: 10, 2: ctxSrc};
    final u = 30;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

class CtxHostE with CtxMixinE {}

void flow_mapentry_value__mixin() {
  p('fixture.dart:300:6 flow_mapentry_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:309:7 CtxMixinC.run');
    var ctxRes = 0;
    final m = {1: 10, 2: 20};
    final u = ctxSrc;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:323:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mapentry_value__call': flow_mapentry_value__call, 'flow_mapentry_value__generic': flow_mapentry_value__generic, 'flow_mapentry_value__file': flow_mapentry_value__file, 'flow_mapentry_value__pkg': flow_mapentry_value__pkg, 'flow_mapentry_value__closure': flow_mapentry_value__closure, 'flow_mapentry_value__iface': flow_mapentry_value__iface, 'flow_mapentry_value__field': flow_mapentry_value__field, 'flow_mapentry_value__elem': flow_mapentry_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mapentry_value__mixin': flow_mapentry_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
