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
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  }
  return x;
}

void flow_continue_after__call() {
  p('fixture.dart:24:6 flow_continue_after__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_continue_after__generic() {
  p('fixture.dart:31:6 flow_continue_after__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  }
  return x;
}

void flow_continue_after__closure() {
  p('fixture.dart:53:6 flow_continue_after__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:56:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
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
    p('fixture.dart:78:7 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    }
    return x;
  }
}

void flow_continue_after__iface() {
  p('fixture.dart:93:6 flow_continue_after__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:104:8 CtxBoxE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    }
    this.f = x;
  }
}

void flow_continue_after__field() {
  p('fixture.dart:119:6 flow_continue_after__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:128:11 ctxElemE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  }
  return <int>[x];
}

void flow_continue_after__elem() {
  p('fixture.dart:142:6 flow_continue_after__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:150:5 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  return x;
}

void flow_continue_cond__call() {
  p('fixture.dart:164:6 flow_continue_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_continue_cond__generic() {
  p('fixture.dart:171:6 flow_continue_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:178:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  return x;
}

void flow_continue_cond__closure() {
  p('fixture.dart:193:6 flow_continue_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:196:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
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
    p('fixture.dart:218:7 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    }
    return x;
  }
}

void flow_continue_cond__iface() {
  p('fixture.dart:233:6 flow_continue_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:244:8 CtxBoxI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    }
    this.f = x;
  }
}

void flow_continue_cond__field() {
  p('fixture.dart:259:6 flow_continue_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:268:11 ctxElemI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  return <int>[x];
}

void flow_continue_cond__elem() {
  p('fixture.dart:282:6 flow_continue_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:290:5 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:304:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:311:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:318:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:333:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:336:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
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
    p('fixture.dart:358:7 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:373:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:384:8 CtxBoxC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    for (var i = 0; i < 2; i++) {
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:399:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:408:11 ctxElemC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:422:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_after__call': flow_continue_after__call, 'flow_continue_after__generic': flow_continue_after__generic, 'flow_continue_after__closure': flow_continue_after__closure, 'flow_continue_after__iface': flow_continue_after__iface, 'flow_continue_after__field': flow_continue_after__field, 'flow_continue_after__elem': flow_continue_after__elem, 'flow_continue_cond__call': flow_continue_cond__call, 'flow_continue_cond__generic': flow_continue_cond__generic, 'flow_continue_cond__closure': flow_continue_cond__closure, 'flow_continue_cond__iface': flow_continue_cond__iface, 'flow_continue_cond__field': flow_continue_cond__field, 'flow_continue_cond__elem': flow_continue_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
