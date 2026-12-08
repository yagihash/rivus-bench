import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

void flow_guarded_bind__call() {
  p('fixture.dart:24:6 flow_guarded_bind__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_guarded_bind__generic() {
  p('fixture.dart:31:6 flow_guarded_bind__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:5 ctxGenE');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

void flow_guarded_bind__closure() {
  p('fixture.dart:53:6 flow_guarded_bind__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:56:17 func-lit');
    var ctxRes = 0;
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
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
    p('fixture.dart:78:7 CtxImplE.run');
    var ctxRes = 0;
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  }
}

void flow_guarded_bind__iface() {
  p('fixture.dart:93:6 flow_guarded_bind__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:104:8 CtxBoxE.run');
    var ctxRes = 0;
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    this.f = ctxRes;
  }
}

void flow_guarded_bind__field() {
  p('fixture.dart:119:6 flow_guarded_bind__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:128:11 ctxElemE');
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return <int>[ctxRes];
}

void flow_guarded_bind__elem() {
  p('fixture.dart:142:6 flow_guarded_bind__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:150:5 ctxCallC');
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

void ctrl_1__call() {
  p('fixture.dart:164:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:171:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:178:5 ctxGenC');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

void ctrl_1__closure() {
  p('fixture.dart:193:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:196:17 func-lit');
    var ctxRes = 0;
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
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
    p('fixture.dart:218:7 CtxImplC.run');
    var ctxRes = 0;
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    return ctxRes;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:233:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:244:8 CtxBoxC.run');
    var ctxRes = 0;
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        ctxRes = x;
      default:
        break;
    }
    this.f = ctxRes;
  }
}

void ctrl_1__field() {
  p('fixture.dart:259:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:268:11 ctxElemC');
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return <int>[ctxRes];
}

void ctrl_1__elem() {
  p('fixture.dart:282:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_guarded_bind__call': flow_guarded_bind__call, 'flow_guarded_bind__generic': flow_guarded_bind__generic, 'flow_guarded_bind__closure': flow_guarded_bind__closure, 'flow_guarded_bind__iface': flow_guarded_bind__iface, 'flow_guarded_bind__field': flow_guarded_bind__field, 'flow_guarded_bind__elem': flow_guarded_bind__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
