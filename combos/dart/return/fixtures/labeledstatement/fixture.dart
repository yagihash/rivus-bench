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
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = ctxSrc;
  }
  return x;
}

void flow_labeled_after__call() {
  p('fixture.dart:25:6 flow_labeled_after__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_labeled_after__generic() {
  p('fixture.dart:32:6 flow_labeled_after__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = ctxSrc;
  }
  return x;
}

void flow_labeled_after__closure() {
  p('fixture.dart:55:6 flow_labeled_after__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:58:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    again:
    {
      if (c >= 0 && d()) {
        break again;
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
    p('fixture.dart:81:7 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    again:
    {
      if (c >= 0 && d()) {
        break again;
      }
      x = ctxSrc;
    }
    return x;
  }
}

void flow_labeled_after__iface() {
  p('fixture.dart:97:6 flow_labeled_after__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:108:8 CtxBoxE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    again:
    {
      if (c >= 0 && d()) {
        break again;
      }
      x = ctxSrc;
    }
    this.f = x;
  }
}

void flow_labeled_after__field() {
  p('fixture.dart:124:6 flow_labeled_after__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:133:11 ctxElemE');
  var x = 10;
  final c = 30;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = ctxSrc;
  }
  return <int>[x];
}

void flow_labeled_after__elem() {
  p('fixture.dart:148:6 flow_labeled_after__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:156:5 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  return x;
}

void flow_labeled_cond__call() {
  p('fixture.dart:171:6 flow_labeled_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

void flow_labeled_cond__generic() {
  p('fixture.dart:178:6 flow_labeled_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:185:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  return x;
}

void flow_labeled_cond__closure() {
  p('fixture.dart:201:6 flow_labeled_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:204:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    again:
    {
      if (c >= 0 && d()) {
        break again;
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
    p('fixture.dart:227:7 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    again:
    {
      if (c >= 0 && d()) {
        break again;
      }
      x = 20;
    }
    return x;
  }
}

void flow_labeled_cond__iface() {
  p('fixture.dart:243:6 flow_labeled_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:254:8 CtxBoxI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    again:
    {
      if (c >= 0 && d()) {
        break again;
      }
      x = 20;
    }
    this.f = x;
  }
}

void flow_labeled_cond__field() {
  p('fixture.dart:270:6 flow_labeled_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:279:11 ctxElemI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  return <int>[x];
}

void flow_labeled_cond__elem() {
  p('fixture.dart:294:6 flow_labeled_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:302:5 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:317:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:324:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:331:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:347:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:350:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    again:
    {
      if (c >= 0 && d()) {
        break again;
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
    p('fixture.dart:373:7 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    again:
    {
      if (c >= 0 && d()) {
        break again;
      }
      x = 20;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:389:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:400:8 CtxBoxC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    again:
    {
      if (c >= 0 && d()) {
        break again;
      }
      x = 20;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:416:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:425:11 ctxElemC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:440:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_labeled_after__call': flow_labeled_after__call, 'flow_labeled_after__generic': flow_labeled_after__generic, 'flow_labeled_after__closure': flow_labeled_after__closure, 'flow_labeled_after__iface': flow_labeled_after__iface, 'flow_labeled_after__field': flow_labeled_after__field, 'flow_labeled_after__elem': flow_labeled_after__elem, 'flow_labeled_cond__call': flow_labeled_cond__call, 'flow_labeled_cond__generic': flow_labeled_cond__generic, 'flow_labeled_cond__closure': flow_labeled_cond__closure, 'flow_labeled_cond__iface': flow_labeled_cond__iface, 'flow_labeled_cond__field': flow_labeled_cond__field, 'flow_labeled_cond__elem': flow_labeled_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
