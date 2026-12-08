import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  int n;
  var x = 20;
  final c = 30;
  final u = 40;
  for (n = ctxSrc; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}

void flow_forexpr_init__call() {
  p('fixture.dart:23:6 flow_forexpr_init__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_forexpr_init__generic() {
  p('fixture.dart:30:6 flow_forexpr_init__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:37:5 ctxGenE');
  final int ctxSrc = ctxP;
  int n;
  var x = 20;
  final c = 30;
  final u = 40;
  for (n = ctxSrc; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}

void flow_forexpr_init__closure() {
  p('fixture.dart:51:6 flow_forexpr_init__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:54:17 func-lit');
    int n;
    var x = 20;
    final c = 30;
    final u = 40;
    for (n = ctxSrc; c >= 0 && d(); ) {
      x = n;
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
    p('fixture.dart:75:7 CtxImplE.run');
    int n;
    var x = 20;
    final c = 30;
    final u = 40;
    for (n = ctxSrc; c >= 0 && d(); ) {
      x = n;
      break;
    }
    return x;
  }
}

void flow_forexpr_init__iface() {
  p('fixture.dart:89:6 flow_forexpr_init__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:100:8 CtxBoxE.run');
    int n;
    var x = 20;
    final c = 30;
    final u = 40;
    for (n = ctxSrc; c >= 0 && d(); ) {
      x = n;
      break;
    }
    this.f = x;
  }
}

void flow_forexpr_init__field() {
  p('fixture.dart:114:6 flow_forexpr_init__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:123:11 ctxElemE');
  int n;
  var x = 20;
  final c = 30;
  final u = 40;
  for (n = ctxSrc; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return <int>[x];
}

void flow_forexpr_init__elem() {
  p('fixture.dart:136:6 flow_forexpr_init__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:144:5 ctxCallI');
  int n;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}

void flow_forexpr_cond__call() {
  p('fixture.dart:157:6 flow_forexpr_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_forexpr_cond__generic() {
  p('fixture.dart:164:6 flow_forexpr_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:171:5 ctxGenI');
  final int ctxSrc = ctxP;
  int n;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}

void flow_forexpr_cond__closure() {
  p('fixture.dart:185:6 flow_forexpr_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:188:17 func-lit');
    int n;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    for (n = 10; c >= 0 && d(); ) {
      x = n;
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
    p('fixture.dart:209:7 CtxImplI.run');
    int n;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    for (n = 10; c >= 0 && d(); ) {
      x = n;
      break;
    }
    return x;
  }
}

void flow_forexpr_cond__iface() {
  p('fixture.dart:223:6 flow_forexpr_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxBoxI.run');
    int n;
    var x = 20;
    final c = ctxSrc;
    final u = 40;
    for (n = 10; c >= 0 && d(); ) {
      x = n;
      break;
    }
    this.f = x;
  }
}

void flow_forexpr_cond__field() {
  p('fixture.dart:248:6 flow_forexpr_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:257:11 ctxElemI');
  int n;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return <int>[x];
}

void flow_forexpr_cond__elem() {
  p('fixture.dart:270:6 flow_forexpr_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:278:5 ctxCallC');
  int n;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:291:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:298:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:305:5 ctxGenC');
  final int ctxSrc = ctxP;
  int n;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:319:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:322:17 func-lit');
    int n;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    for (n = 10; c >= 0 && d(); ) {
      x = n;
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
    p('fixture.dart:343:7 CtxImplC.run');
    int n;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    for (n = 10; c >= 0 && d(); ) {
      x = n;
      break;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:357:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:368:8 CtxBoxC.run');
    int n;
    var x = 20;
    final c = 30;
    final u = ctxSrc;
    for (n = 10; c >= 0 && d(); ) {
      x = n;
      break;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:382:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:391:11 ctxElemC');
  int n;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:404:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forexpr_init__call': flow_forexpr_init__call, 'flow_forexpr_init__generic': flow_forexpr_init__generic, 'flow_forexpr_init__closure': flow_forexpr_init__closure, 'flow_forexpr_init__iface': flow_forexpr_init__iface, 'flow_forexpr_init__field': flow_forexpr_init__field, 'flow_forexpr_init__elem': flow_forexpr_init__elem, 'flow_forexpr_cond__call': flow_forexpr_cond__call, 'flow_forexpr_cond__generic': flow_forexpr_cond__generic, 'flow_forexpr_cond__closure': flow_forexpr_cond__closure, 'flow_forexpr_cond__iface': flow_forexpr_cond__iface, 'flow_forexpr_cond__field': flow_forexpr_cond__field, 'flow_forexpr_cond__elem': flow_forexpr_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
