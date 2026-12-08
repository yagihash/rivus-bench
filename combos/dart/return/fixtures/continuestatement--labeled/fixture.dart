import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  return x;
}

void flow_continue_inner__call() {
  p('fixture.dart:28:6 flow_continue_inner__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_continue_inner__generic() {
  p('fixture.dart:35:6 flow_continue_inner__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:42:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  return x;
}

void flow_continue_inner__closure() {
  p('fixture.dart:61:6 flow_continue_inner__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:64:17 func-lit');
    var x = 10;
    final c = 40;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = ctxSrc;
      }
      x = 30;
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
    p('fixture.dart:90:7 CtxImplE.run');
    var x = 10;
    final c = 40;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = ctxSrc;
      }
      x = 30;
    }
    return x;
  }
}

void flow_continue_inner__iface() {
  p('fixture.dart:109:6 flow_continue_inner__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:120:8 CtxBoxE.run');
    var x = 10;
    final c = 40;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = ctxSrc;
      }
      x = 30;
    }
    this.f = x;
  }
}

void flow_continue_inner__field() {
  p('fixture.dart:139:6 flow_continue_inner__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:148:11 ctxElemE');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  return <int>[x];
}

void flow_continue_inner__elem() {
  p('fixture.dart:166:6 flow_continue_inner__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:174:5 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  return x;
}

void flow_continue_outer_cond__call() {
  p('fixture.dart:192:6 flow_continue_outer_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_continue_outer_cond__generic() {
  p('fixture.dart:199:6 flow_continue_outer_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:206:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  return x;
}

void flow_continue_outer_cond__closure() {
  p('fixture.dart:225:6 flow_continue_outer_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:228:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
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
    p('fixture.dart:254:7 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
    }
    return x;
  }
}

void flow_continue_outer_cond__iface() {
  p('fixture.dart:273:6 flow_continue_outer_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:284:8 CtxBoxI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
    }
    this.f = x;
  }
}

void flow_continue_outer_cond__field() {
  p('fixture.dart:303:6 flow_continue_outer_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:312:11 ctxElemI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  return <int>[x];
}

void flow_continue_outer_cond__elem() {
  p('fixture.dart:330:6 flow_continue_outer_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:338:5 ctxCallC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:356:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:363:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:370:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:389:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:392:17 func-lit');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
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
    p('fixture.dart:418:7 CtxImplC.run');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:437:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:448:8 CtxBoxC.run');
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    outer:
    for (var i = 0; i < 2; i++) {
      for (var j = 0; j < 2; j++) {
        if (c >= 0 && d()) {
          continue outer;
        }
        x = 20;
      }
      x = 30;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:467:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:476:11 ctxElemC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:494:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_inner__call': flow_continue_inner__call, 'flow_continue_inner__generic': flow_continue_inner__generic, 'flow_continue_inner__closure': flow_continue_inner__closure, 'flow_continue_inner__iface': flow_continue_inner__iface, 'flow_continue_inner__field': flow_continue_inner__field, 'flow_continue_inner__elem': flow_continue_inner__elem, 'flow_continue_outer_cond__call': flow_continue_outer_cond__call, 'flow_continue_outer_cond__generic': flow_continue_outer_cond__generic, 'flow_continue_outer_cond__closure': flow_continue_outer_cond__closure, 'flow_continue_outer_cond__iface': flow_continue_outer_cond__iface, 'flow_continue_outer_cond__field': flow_continue_outer_cond__field, 'flow_continue_outer_cond__elem': flow_continue_outer_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
