import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  return x;
}

void flow_then__call() {
  p('fixture.dart:21:6 flow_then__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_then__generic() {
  p('fixture.dart:28:6 flow_then__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  return x;
}

void flow_then__closure() {
  p('fixture.dart:47:6 flow_then__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:50:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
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
    p('fixture.dart:69:7 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    return x;
  }
}

void flow_then__iface() {
  p('fixture.dart:81:6 flow_then__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:92:8 CtxBoxE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    if (c >= 0 && d()) {
      x = ctxSrc;
    }
    this.f = x;
  }
}

void flow_then__field() {
  p('fixture.dart:104:6 flow_then__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:113:11 ctxElemE');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  return <int>[x];
}

void flow_then__elem() {
  p('fixture.dart:124:6 flow_then__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:132:5 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  return x;
}

void flow_short_circuit__call() {
  p('fixture.dart:143:6 flow_short_circuit__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_short_circuit__generic() {
  p('fixture.dart:150:6 flow_short_circuit__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:157:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  return x;
}

void flow_short_circuit__closure() {
  p('fixture.dart:169:6 flow_short_circuit__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:172:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    if (c >= 0 && d()) {
      x = 20;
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
    p('fixture.dart:191:7 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    if (c >= 0 && d()) {
      x = 20;
    }
    return x;
  }
}

void flow_short_circuit__iface() {
  p('fixture.dart:203:6 flow_short_circuit__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:214:8 CtxBoxI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    if (c >= 0 && d()) {
      x = 20;
    }
    this.f = x;
  }
}

void flow_short_circuit__field() {
  p('fixture.dart:226:6 flow_short_circuit__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:235:11 ctxElemI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  return <int>[x];
}

void flow_short_circuit__elem() {
  p('fixture.dart:246:6 flow_short_circuit__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:254:5 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:265:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:272:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:279:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:291:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:294:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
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
    p('fixture.dart:313:7 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:325:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:336:8 CtxBoxC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    if (c >= 0 && d()) {
      x = 20;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:348:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:357:11 ctxElemC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:368:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_then__call': flow_then__call, 'flow_then__generic': flow_then__generic, 'flow_then__closure': flow_then__closure, 'flow_then__iface': flow_then__iface, 'flow_then__field': flow_then__field, 'flow_then__elem': flow_then__elem, 'flow_short_circuit__call': flow_short_circuit__call, 'flow_short_circuit__generic': flow_short_circuit__generic, 'flow_short_circuit__closure': flow_short_circuit__closure, 'flow_short_circuit__iface': flow_short_circuit__iface, 'flow_short_circuit__field': flow_short_circuit__field, 'flow_short_circuit__elem': flow_short_circuit__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
