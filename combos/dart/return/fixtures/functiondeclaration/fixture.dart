import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  int pass(int v) {
    p('fixture.dart:12:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

void flow_fn_arg_return__call() {
  p('fixture.dart:22:6 flow_fn_arg_return__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_fn_arg_return__generic() {
  p('fixture.dart:29:6 flow_fn_arg_return__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:5 ctxGenE');
  final int ctxSrc = ctxP;
  int pass(int v) {
    p('fixture.dart:39:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

void flow_fn_arg_return__closure() {
  p('fixture.dart:49:6 flow_fn_arg_return__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:52:17 func-lit');
    int pass(int v) {
      p('fixture.dart:54:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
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
    p('fixture.dart:72:7 CtxImplE.run');
    int pass(int v) {
      p('fixture.dart:74:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    return r;
  }
}

void flow_fn_arg_return__iface() {
  p('fixture.dart:85:6 flow_fn_arg_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:96:8 CtxBoxE.run');
    int pass(int v) {
      p('fixture.dart:98:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    this.f = r;
  }
}

void flow_fn_arg_return__field() {
  p('fixture.dart:109:6 flow_fn_arg_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:118:11 ctxElemE');
  int pass(int v) {
    p('fixture.dart:120:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return <int>[r];
}

void flow_fn_arg_return__elem() {
  p('fixture.dart:130:6 flow_fn_arg_return__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:138:5 ctxCallC');
  int pass(int v) {
    p('fixture.dart:140:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:150:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:157:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:164:5 ctxGenC');
  final int ctxSrc = ctxP;
  int pass(int v) {
    p('fixture.dart:167:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

void ctrl_1__closure() {
  p('fixture.dart:177:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:180:17 func-lit');
    int pass(int v) {
      p('fixture.dart:182:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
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
    p('fixture.dart:200:7 CtxImplC.run');
    int pass(int v) {
      p('fixture.dart:202:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:213:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:224:8 CtxBoxC.run');
    int pass(int v) {
      p('fixture.dart:226:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:237:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:246:11 ctxElemC');
  int pass(int v) {
    p('fixture.dart:248:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:258:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return__call': flow_fn_arg_return__call, 'flow_fn_arg_return__generic': flow_fn_arg_return__generic, 'flow_fn_arg_return__closure': flow_fn_arg_return__closure, 'flow_fn_arg_return__iface': flow_fn_arg_return__iface, 'flow_fn_arg_return__field': flow_fn_arg_return__field, 'flow_fn_arg_return__elem': flow_fn_arg_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
