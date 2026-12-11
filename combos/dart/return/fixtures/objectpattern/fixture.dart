import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallI(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallI');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

void flow_objpat_getter__call() {
  p('fixture.dart:24:6 flow_objpat_getter__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_objpat_getter__generic() {
  p('fixture.dart:31:6 flow_objpat_getter__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:38:5 ctxGenI');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

void flow_objpat_getter__file() {
  p('fixture.dart:50:6 flow_objpat_getter__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_objpat_getter__pkg() {
  p('fixture.dart:57:6 flow_objpat_getter__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_objpat_getter__closure() {
  p('fixture.dart:64:6 flow_objpat_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    var ctxRes = 0;
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:86:7 CtxImplI.run');
    var ctxRes = 0;
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

void flow_objpat_getter__iface() {
  p('fixture.dart:98:6 flow_objpat_getter__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:109:8 CtxBoxI.run');
    var ctxRes = 0;
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      ctxRes = v;
    }
    this.f = ctxRes;
  }
}

void flow_objpat_getter__field() {
  p('fixture.dart:121:6 flow_objpat_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:130:11 ctxElemI');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    ctxRes = v;
  }
  return <int>[ctxRes];
}

void flow_objpat_getter__elem() {
  p('fixture.dart:141:6 flow_objpat_getter__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:149:5 ctxCallC');
  var ctxRes = 0;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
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
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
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
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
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
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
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
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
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
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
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

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:286:7 CtxMixinI.run');
    var ctxRes = 0;
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

class CtxHostI with CtxMixinI {}

void flow_objpat_getter__mixin() {
  p('fixture.dart:300:6 flow_objpat_getter__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:309:7 CtxMixinC.run');
    var ctxRes = 0;
    final l = [10, 20];
    final u = ctxSrc;
    if (l case List(last: var v)) {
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

final Map<String, dynamic Function()> flowVariants = {'flow_objpat_getter__call': flow_objpat_getter__call, 'flow_objpat_getter__generic': flow_objpat_getter__generic, 'flow_objpat_getter__file': flow_objpat_getter__file, 'flow_objpat_getter__pkg': flow_objpat_getter__pkg, 'flow_objpat_getter__closure': flow_objpat_getter__closure, 'flow_objpat_getter__iface': flow_objpat_getter__iface, 'flow_objpat_getter__field': flow_objpat_getter__field, 'flow_objpat_getter__elem': flow_objpat_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_objpat_getter__mixin': flow_objpat_getter__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
