import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forparts_first__call() {
  p('fixture.dart:22:6 flow_forparts_first__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_forparts_first__generic() {
  p('fixture.dart:29:6 flow_forparts_first__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forparts_first__closure() {
  p('fixture.dart:49:6 flow_forparts_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:52:17 func-lit');
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:72:7 CtxImplE.run');
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void flow_forparts_first__iface() {
  p('fixture.dart:85:6 flow_forparts_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:96:8 CtxBoxE.run');
    var x = 30;
    final c = 40;
    final u = 50;
    for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void flow_forparts_first__field() {
  p('fixture.dart:109:6 flow_forparts_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:118:11 ctxElemE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void flow_forparts_first__elem() {
  p('fixture.dart:130:6 flow_forparts_first__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:138:5 ctxCallI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forparts_cond__call() {
  p('fixture.dart:150:6 flow_forparts_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_forparts_cond__generic() {
  p('fixture.dart:157:6 flow_forparts_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:164:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void flow_forparts_cond__closure() {
  p('fixture.dart:177:6 flow_forparts_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:180:17 func-lit');
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:200:7 CtxImplI.run');
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void flow_forparts_cond__iface() {
  p('fixture.dart:213:6 flow_forparts_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:224:8 CtxBoxI.run');
    var x = 30;
    final c = ctxSrc;
    final u = 50;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void flow_forparts_cond__field() {
  p('fixture.dart:237:6 flow_forparts_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:246:11 ctxElemI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void flow_forparts_cond__elem() {
  p('fixture.dart:258:6 flow_forparts_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:266:5 ctxCallC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:278:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:285:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:292:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:305:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:308:17 func-lit');
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:328:7 CtxImplC.run');
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:341:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:352:8 CtxBoxC.run');
    var x = 30;
    final c = 40;
    final u = ctxSrc;
    for (var i = 10, j = 20; c >= 0 && d(); ) {
      x = d() ? i : j;
      break;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:365:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:374:11 ctxElemC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:386:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forparts_first__call': flow_forparts_first__call, 'flow_forparts_first__generic': flow_forparts_first__generic, 'flow_forparts_first__closure': flow_forparts_first__closure, 'flow_forparts_first__iface': flow_forparts_first__iface, 'flow_forparts_first__field': flow_forparts_first__field, 'flow_forparts_first__elem': flow_forparts_first__elem, 'flow_forparts_cond__call': flow_forparts_cond__call, 'flow_forparts_cond__generic': flow_forparts_cond__generic, 'flow_forparts_cond__closure': flow_forparts_cond__closure, 'flow_forparts_cond__iface': flow_forparts_cond__iface, 'flow_forparts_cond__field': flow_forparts_cond__field, 'flow_forparts_cond__elem': flow_forparts_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
