import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallE');
  int pass(int v) {
    p('fixture.dart:15:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

void flow_fn_arg_return__call() {
  p('fixture.dart:25:6 flow_fn_arg_return__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_fn_arg_return__generic() {
  p('fixture.dart:31:6 flow_fn_arg_return__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:37:6 ctxGenE');
  final int ctxSrc = ctxP;
  int pass(int v) {
    p('fixture.dart:40:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

void flow_fn_arg_return__file() {
  p('fixture.dart:50:6 flow_fn_arg_return__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_fn_arg_return__pkg() {
  p('fixture.dart:56:6 flow_fn_arg_return__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_fn_arg_return__closure() {
  p('fixture.dart:62:6 flow_fn_arg_return__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:65:17 func-lit');
    int pass(int v) {
      p('fixture.dart:67:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:84:8 CtxImplE.run');
    int pass(int v) {
      p('fixture.dart:86:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    sink(r);
  }
}

void flow_fn_arg_return__iface() {
  p('fixture.dart:97:6 flow_fn_arg_return__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_fn_arg_return__field() {
  p('fixture.dart:108:6 flow_fn_arg_return__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int pass(int v) {
    p('fixture.dart:114:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

void flow_fn_arg_return__elem() {
  p('fixture.dart:124:6 flow_fn_arg_return__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int pass(int v) {
    p('fixture.dart:129:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:139:6 ctxCallC');
  int pass(int v) {
    p('fixture.dart:141:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:151:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:157:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:163:6 ctxGenC');
  final int ctxSrc = ctxP;
  int pass(int v) {
    p('fixture.dart:166:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:176:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:182:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:188:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:191:17 func-lit');
    int pass(int v) {
      p('fixture.dart:193:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:210:8 CtxImplC.run');
    int pass(int v) {
      p('fixture.dart:212:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:223:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:234:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  int pass(int v) {
    p('fixture.dart:240:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:250:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  int pass(int v) {
    p('fixture.dart:255:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return__call': flow_fn_arg_return__call, 'flow_fn_arg_return__generic': flow_fn_arg_return__generic, 'flow_fn_arg_return__file': flow_fn_arg_return__file, 'flow_fn_arg_return__pkg': flow_fn_arg_return__pkg, 'flow_fn_arg_return__closure': flow_fn_arg_return__closure, 'flow_fn_arg_return__iface': flow_fn_arg_return__iface, 'flow_fn_arg_return__field': flow_fn_arg_return__field, 'flow_fn_arg_return__elem': flow_fn_arg_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
