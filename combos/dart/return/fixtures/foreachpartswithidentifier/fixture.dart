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
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [ctxSrc, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}

void flow_foreachid_first__call() {
  p('fixture.dart:26:6 flow_foreachid_first__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_foreachid_first__generic() {
  p('fixture.dart:33:6 flow_foreachid_first__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [ctxSrc, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}

void flow_foreachid_first__file() {
  p('fixture.dart:54:6 flow_foreachid_first__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_foreachid_first__pkg() {
  p('fixture.dart:61:6 flow_foreachid_first__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_foreachid_first__closure() {
  p('fixture.dart:68:6 flow_foreachid_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
    final c = 30;
    final u = 40;
    var e = 0;
    for (e in [ctxSrc, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:92:7 CtxImplE.run');
    final c = 30;
    final u = 40;
    var e = 0;
    for (e in [ctxSrc, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  }
}

void flow_foreachid_first__iface() {
  p('fixture.dart:106:6 flow_foreachid_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:117:8 CtxBoxE.run');
    final c = 30;
    final u = 40;
    var e = 0;
    for (e in [ctxSrc, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    this.f = e;
  }
}

void flow_foreachid_first__field() {
  p('fixture.dart:131:6 flow_foreachid_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:140:11 ctxElemE');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [ctxSrc, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return <int>[e];
}

void flow_foreachid_first__elem() {
  p('fixture.dart:153:6 flow_foreachid_first__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:161:5 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}

void flow_foreachid_cond__call() {
  p('fixture.dart:174:6 flow_foreachid_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_foreachid_cond__generic() {
  p('fixture.dart:181:6 flow_foreachid_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:188:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}

void flow_foreachid_cond__file() {
  p('fixture.dart:202:6 flow_foreachid_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_foreachid_cond__pkg() {
  p('fixture.dart:209:6 flow_foreachid_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

void flow_foreachid_cond__closure() {
  p('fixture.dart:216:6 flow_foreachid_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:219:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:240:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  }
}

void flow_foreachid_cond__iface() {
  p('fixture.dart:254:6 flow_foreachid_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:265:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 40;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    this.f = e;
  }
}

void flow_foreachid_cond__field() {
  p('fixture.dart:279:6 flow_foreachid_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:288:11 ctxElemI');
  final c = ctxSrc;
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return <int>[e];
}

void flow_foreachid_cond__elem() {
  p('fixture.dart:301:6 flow_foreachid_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:309:5 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}

void ctrl_1__call() {
  p('fixture.dart:322:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:329:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:336:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return e;
}

void ctrl_1__file() {
  p('fixture.dart:350:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:357:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:364:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:367:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:388:7 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:402:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:413:8 CtxBoxC.run');
    final c = 30;
    final u = ctxSrc;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    this.f = e;
  }
}

void ctrl_1__field() {
  p('fixture.dart:427:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:436:11 ctxElemC');
  final c = 30;
  final u = ctxSrc;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  return <int>[e];
}

void ctrl_1__elem() {
  p('fixture.dart:449:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:458:7 CtxMixinE.run');
    final c = 30;
    final u = 40;
    var e = 0;
    for (e in [ctxSrc, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  }
}

class CtxHostE with CtxMixinE {}

void flow_foreachid_first__mixin() {
  p('fixture.dart:474:6 flow_foreachid_first__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:483:7 CtxMixinI.run');
    final c = ctxSrc;
    final u = 40;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  }
}

class CtxHostI with CtxMixinI {}

void flow_foreachid_cond__mixin() {
  p('fixture.dart:499:6 flow_foreachid_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:508:7 CtxMixinC.run');
    final c = 30;
    final u = ctxSrc;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    return e;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:524:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_foreachid_first__call': flow_foreachid_first__call, 'flow_foreachid_first__generic': flow_foreachid_first__generic, 'flow_foreachid_first__file': flow_foreachid_first__file, 'flow_foreachid_first__pkg': flow_foreachid_first__pkg, 'flow_foreachid_first__closure': flow_foreachid_first__closure, 'flow_foreachid_first__iface': flow_foreachid_first__iface, 'flow_foreachid_first__field': flow_foreachid_first__field, 'flow_foreachid_first__elem': flow_foreachid_first__elem, 'flow_foreachid_cond__call': flow_foreachid_cond__call, 'flow_foreachid_cond__generic': flow_foreachid_cond__generic, 'flow_foreachid_cond__file': flow_foreachid_cond__file, 'flow_foreachid_cond__pkg': flow_foreachid_cond__pkg, 'flow_foreachid_cond__closure': flow_foreachid_cond__closure, 'flow_foreachid_cond__iface': flow_foreachid_cond__iface, 'flow_foreachid_cond__field': flow_foreachid_cond__field, 'flow_foreachid_cond__elem': flow_foreachid_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_foreachid_first__mixin': flow_foreachid_first__mixin, 'flow_foreachid_cond__mixin': flow_foreachid_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
