import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:15:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

void flow_localfn_capture__call() {
  p('fixture.dart:23:6 flow_localfn_capture__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_localfn_capture__generic() {
  p('fixture.dart:30:6 flow_localfn_capture__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:37:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:43:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

void flow_localfn_capture__closure() {
  p('fixture.dart:51:6 flow_localfn_capture__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:54:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:59:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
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
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:80:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  }
}

void flow_localfn_capture__iface() {
  p('fixture.dart:89:6 flow_localfn_capture__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:100:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:105:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    this.f = r;
  }
}

void flow_localfn_capture__field() {
  p('fixture.dart:114:6 flow_localfn_capture__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:123:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:128:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return <int>[r];
}

void flow_localfn_capture__elem() {
  p('fixture.dart:136:6 flow_localfn_capture__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:144:5 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:149:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:157:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:164:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:171:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:177:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

void ctrl_1__closure() {
  p('fixture.dart:185:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:188:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:193:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:209:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:214:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:223:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:239:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:248:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:257:11 ctxElemC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:262:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:270:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture__call': flow_localfn_capture__call, 'flow_localfn_capture__generic': flow_localfn_capture__generic, 'flow_localfn_capture__closure': flow_localfn_capture__closure, 'flow_localfn_capture__iface': flow_localfn_capture__iface, 'flow_localfn_capture__field': flow_localfn_capture__field, 'flow_localfn_capture__elem': flow_localfn_capture__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
