import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  var ctxRes = 0;
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

void flow_mapentry_value__call() {
  p('fixture.dart:21:6 flow_mapentry_value__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_mapentry_value__generic() {
  p('fixture.dart:28:6 flow_mapentry_value__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:5 ctxGenE');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

void flow_mapentry_value__closure() {
  p('fixture.dart:47:6 flow_mapentry_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:50:17 func-lit');
    var ctxRes = 0;
    final m = {1: 10, 2: ctxSrc};
    final u = 30;
    if (m case {2: var v}) {
      ctxRes = v;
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
    p('fixture.dart:69:7 CtxImplE.run');
    var ctxRes = 0;
    final m = {1: 10, 2: ctxSrc};
    final u = 30;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

void flow_mapentry_value__iface() {
  p('fixture.dart:81:6 flow_mapentry_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:92:8 CtxBoxE.run');
    var ctxRes = 0;
    final m = {1: 10, 2: ctxSrc};
    final u = 30;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    this.f = ctxRes;
  }
}

void flow_mapentry_value__field() {
  p('fixture.dart:104:6 flow_mapentry_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:113:11 ctxElemE');
  var ctxRes = 0;
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return <int>[ctxRes];
}

void flow_mapentry_value__elem() {
  p('fixture.dart:124:6 flow_mapentry_value__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:132:5 ctxCallC');
  var ctxRes = 0;
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

void ctrl_1__call() {
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:150:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:157:5 ctxGenC');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

void ctrl_1__closure() {
  p('fixture.dart:169:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:172:17 func-lit');
    var ctxRes = 0;
    final m = {1: 10, 2: 20};
    final u = ctxSrc;
    if (m case {2: var v}) {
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
    p('fixture.dart:191:7 CtxImplC.run');
    var ctxRes = 0;
    final m = {1: 10, 2: 20};
    final u = ctxSrc;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:203:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:214:8 CtxBoxC.run');
    var ctxRes = 0;
    final m = {1: 10, 2: 20};
    final u = ctxSrc;
    if (m case {2: var v}) {
      ctxRes = v;
    }
    this.f = ctxRes;
  }
}

void ctrl_1__field() {
  p('fixture.dart:226:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:235:11 ctxElemC');
  var ctxRes = 0;
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return <int>[ctxRes];
}

void ctrl_1__elem() {
  p('fixture.dart:246:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mapentry_value__call': flow_mapentry_value__call, 'flow_mapentry_value__generic': flow_mapentry_value__generic, 'flow_mapentry_value__closure': flow_mapentry_value__closure, 'flow_mapentry_value__iface': flow_mapentry_value__iface, 'flow_mapentry_value__field': flow_mapentry_value__field, 'flow_mapentry_value__elem': flow_mapentry_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
