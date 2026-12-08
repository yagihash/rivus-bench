import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  var x = 0;
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = ctxSrc;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

void flow_cont_case1__call() {
  p('fixture.dart:30:6 flow_cont_case1__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_cont_case1__generic() {
  p('fixture.dart:37:6 flow_cont_case1__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 0;
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = ctxSrc;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

void flow_cont_case1__closure() {
  p('fixture.dart:65:6 flow_cont_case1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:68:17 func-lit');
    var x = 0;
    final c = 30;
    final u = 40;
    final k = 1;
    switch (k) {
      case 1:
        x = ctxSrc;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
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
    p('fixture.dart:96:7 CtxImplE.run');
    var x = 0;
    final c = 30;
    final u = 40;
    final k = 1;
    switch (k) {
      case 1:
        x = ctxSrc;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    return x;
  }
}

void flow_cont_case1__iface() {
  p('fixture.dart:117:6 flow_cont_case1__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:128:8 CtxBoxE.run');
    var x = 0;
    final c = 30;
    final u = 40;
    final k = 1;
    switch (k) {
      case 1:
        x = ctxSrc;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    this.f = x;
  }
}

void flow_cont_case1__field() {
  p('fixture.dart:149:6 flow_cont_case1__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:158:11 ctxElemE');
  var x = 0;
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = ctxSrc;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return <int>[x];
}

void flow_cont_case1__elem() {
  p('fixture.dart:178:6 flow_cont_case1__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:186:5 ctxCallI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

void flow_cont_cond__call() {
  p('fixture.dart:206:6 flow_cont_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_cont_cond__generic() {
  p('fixture.dart:213:6 flow_cont_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:220:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

void flow_cont_cond__closure() {
  p('fixture.dart:241:6 flow_cont_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:244:17 func-lit');
    var x = 0;
    final c = ctxSrc;
    final u = 40;
    final k = 1;
    switch (k) {
      case 1:
        x = 10;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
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
    p('fixture.dart:272:7 CtxImplI.run');
    var x = 0;
    final c = ctxSrc;
    final u = 40;
    final k = 1;
    switch (k) {
      case 1:
        x = 10;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    return x;
  }
}

void flow_cont_cond__iface() {
  p('fixture.dart:293:6 flow_cont_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:304:8 CtxBoxI.run');
    var x = 0;
    final c = ctxSrc;
    final u = 40;
    final k = 1;
    switch (k) {
      case 1:
        x = 10;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    this.f = x;
  }
}

void flow_cont_cond__field() {
  p('fixture.dart:325:6 flow_cont_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:334:11 ctxElemI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return <int>[x];
}

void flow_cont_cond__elem() {
  p('fixture.dart:354:6 flow_cont_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:362:5 ctxCallC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:382:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:389:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:396:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:417:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:420:17 func-lit');
    var x = 0;
    final c = 30;
    final u = ctxSrc;
    final k = 1;
    switch (k) {
      case 1:
        x = 10;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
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
    p('fixture.dart:448:7 CtxImplC.run');
    var x = 0;
    final c = 30;
    final u = ctxSrc;
    final k = 1;
    switch (k) {
      case 1:
        x = 10;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:469:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:480:8 CtxBoxC.run');
    var x = 0;
    final c = 30;
    final u = ctxSrc;
    final k = 1;
    switch (k) {
      case 1:
        x = 10;
        if (c >= 0 && d()) {
          continue next;
        }
        break;
      next:
      case 2:
        x = 20;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:501:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:510:11 ctxElemC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:530:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_cont_case1__call': flow_cont_case1__call, 'flow_cont_case1__generic': flow_cont_case1__generic, 'flow_cont_case1__closure': flow_cont_case1__closure, 'flow_cont_case1__iface': flow_cont_case1__iface, 'flow_cont_case1__field': flow_cont_case1__field, 'flow_cont_case1__elem': flow_cont_case1__elem, 'flow_cont_cond__call': flow_cont_cond__call, 'flow_cont_cond__generic': flow_cont_cond__generic, 'flow_cont_cond__closure': flow_cont_cond__closure, 'flow_cont_cond__iface': flow_cont_cond__iface, 'flow_cont_cond__field': flow_cont_cond__field, 'flow_cont_cond__elem': flow_cont_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
