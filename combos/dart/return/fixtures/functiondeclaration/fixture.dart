import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallE');
  int pass(int v) {
    p('fixture.dart:15:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

void flow_fn_arg_return__call() {
  p('fixture.dart:25:6 flow_fn_arg_return__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_fn_arg_return__generic() {
  p('fixture.dart:32:6 flow_fn_arg_return__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:5 ctxGenE');
  final int ctxSrc = ctxP;
  int pass(int v) {
    p('fixture.dart:42:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

void flow_fn_arg_return__file() {
  p('fixture.dart:52:6 flow_fn_arg_return__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_fn_arg_return__pkg() {
  p('fixture.dart:59:6 flow_fn_arg_return__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_fn_arg_return__closure() {
  p('fixture.dart:66:6 flow_fn_arg_return__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    int pass(int v) {
      p('fixture.dart:71:9 pass');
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
    p('fixture.dart:89:7 CtxImplE.run');
    int pass(int v) {
      p('fixture.dart:91:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    return r;
  }
}

void flow_fn_arg_return__iface() {
  p('fixture.dart:102:6 flow_fn_arg_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:113:8 CtxBoxE.run');
    int pass(int v) {
      p('fixture.dart:115:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    this.f = r;
  }
}

void flow_fn_arg_return__field() {
  p('fixture.dart:126:6 flow_fn_arg_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:135:11 ctxElemE');
  int pass(int v) {
    p('fixture.dart:137:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return <int>[r];
}

void flow_fn_arg_return__elem() {
  p('fixture.dart:147:6 flow_fn_arg_return__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:155:5 ctxCallC');
  int pass(int v) {
    p('fixture.dart:157:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:167:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:174:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:181:5 ctxGenC');
  final int ctxSrc = ctxP;
  int pass(int v) {
    p('fixture.dart:184:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

void ctrl_1__file() {
  p('fixture.dart:194:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:201:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:208:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:211:17 func-lit');
    int pass(int v) {
      p('fixture.dart:213:9 pass');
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
    p('fixture.dart:231:7 CtxImplC.run');
    int pass(int v) {
      p('fixture.dart:233:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:244:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:255:8 CtxBoxC.run');
    int pass(int v) {
      p('fixture.dart:257:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:268:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:277:11 ctxElemC');
  int pass(int v) {
    p('fixture.dart:279:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:289:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:298:7 CtxMixinE.run');
    int pass(int v) {
      p('fixture.dart:300:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_fn_arg_return__mixin() {
  p('fixture.dart:313:6 flow_fn_arg_return__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:322:7 CtxMixinC.run');
    int pass(int v) {
      p('fixture.dart:324:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:337:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return__call': flow_fn_arg_return__call, 'flow_fn_arg_return__generic': flow_fn_arg_return__generic, 'flow_fn_arg_return__file': flow_fn_arg_return__file, 'flow_fn_arg_return__pkg': flow_fn_arg_return__pkg, 'flow_fn_arg_return__closure': flow_fn_arg_return__closure, 'flow_fn_arg_return__iface': flow_fn_arg_return__iface, 'flow_fn_arg_return__field': flow_fn_arg_return__field, 'flow_fn_arg_return__elem': flow_fn_arg_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_fn_arg_return__mixin': flow_fn_arg_return__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
