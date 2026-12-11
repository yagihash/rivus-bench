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

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:265:6 ctxCallSE');
  String pass(String v) {
    p('fixture.dart:267:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

void flow_fn_arg_return_string__call() {
  p('fixture.dart:277:6 flow_fn_arg_return_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_fn_arg_return_string__generic() {
  p('fixture.dart:283:6 flow_fn_arg_return_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:289:6 ctxGenSE');
  final String ctxSrc = ctxP;
  String pass(String v) {
    p('fixture.dart:292:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

void flow_fn_arg_return_string__file() {
  p('fixture.dart:302:6 flow_fn_arg_return_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_fn_arg_return_string__pkg() {
  p('fixture.dart:308:6 flow_fn_arg_return_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_fn_arg_return_string__closure() {
  p('fixture.dart:314:6 flow_fn_arg_return_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:317:17 func-lit');
    String pass(String v) {
      p('fixture.dart:319:12 pass');
      return v;
    }
    final a = ctxSrc;
    final u = "c20";
    final r = pass(a);
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:336:8 CtxImplSE.run');
    String pass(String v) {
      p('fixture.dart:338:12 pass');
      return v;
    }
    final a = ctxSrc;
    final u = "c20";
    final r = pass(a);
    sinkString(r);
  }
}

void flow_fn_arg_return_string__iface() {
  p('fixture.dart:349:6 flow_fn_arg_return_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_fn_arg_return_string__field() {
  p('fixture.dart:360:6 flow_fn_arg_return_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  String pass(String v) {
    p('fixture.dart:366:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

void flow_fn_arg_return_string__elem() {
  p('fixture.dart:376:6 flow_fn_arg_return_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  String pass(String v) {
    p('fixture.dart:381:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:391:6 ctxCallSC');
  String pass(String v) {
    p('fixture.dart:393:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:403:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:409:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:415:6 ctxGenSC');
  final String ctxSrc = ctxP;
  String pass(String v) {
    p('fixture.dart:418:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

void ctrl_2__file() {
  p('fixture.dart:428:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:434:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:440:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:443:17 func-lit');
    String pass(String v) {
      p('fixture.dart:445:12 pass');
      return v;
    }
    final a = "c10";
    final u = ctxSrc;
    final r = pass(a);
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:462:8 CtxImplSC.run');
    String pass(String v) {
      p('fixture.dart:464:12 pass');
      return v;
    }
    final a = "c10";
    final u = ctxSrc;
    final r = pass(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:475:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:486:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  String pass(String v) {
    p('fixture.dart:492:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:502:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  String pass(String v) {
    p('fixture.dart:507:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:518:8 CtxMixinE.run');
    int pass(int v) {
      p('fixture.dart:520:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_fn_arg_return__mixin() {
  p('fixture.dart:533:6 flow_fn_arg_return__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:541:8 CtxMixinC.run');
    int pass(int v) {
      p('fixture.dart:543:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:556:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:564:8 CtxMixinSE.run');
    String pass(String v) {
      p('fixture.dart:566:12 pass');
      return v;
    }
    final a = ctxSrc;
    final u = "c20";
    final r = pass(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_fn_arg_return_string__mixin() {
  p('fixture.dart:579:6 flow_fn_arg_return_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:587:8 CtxMixinSC.run');
    String pass(String v) {
      p('fixture.dart:589:12 pass');
      return v;
    }
    final a = "c10";
    final u = ctxSrc;
    final r = pass(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:602:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return__call': flow_fn_arg_return__call, 'flow_fn_arg_return__generic': flow_fn_arg_return__generic, 'flow_fn_arg_return__file': flow_fn_arg_return__file, 'flow_fn_arg_return__pkg': flow_fn_arg_return__pkg, 'flow_fn_arg_return__closure': flow_fn_arg_return__closure, 'flow_fn_arg_return__iface': flow_fn_arg_return__iface, 'flow_fn_arg_return__field': flow_fn_arg_return__field, 'flow_fn_arg_return__elem': flow_fn_arg_return__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_fn_arg_return_string__call': flow_fn_arg_return_string__call, 'flow_fn_arg_return_string__generic': flow_fn_arg_return_string__generic, 'flow_fn_arg_return_string__file': flow_fn_arg_return_string__file, 'flow_fn_arg_return_string__pkg': flow_fn_arg_return_string__pkg, 'flow_fn_arg_return_string__closure': flow_fn_arg_return_string__closure, 'flow_fn_arg_return_string__iface': flow_fn_arg_return_string__iface, 'flow_fn_arg_return_string__field': flow_fn_arg_return_string__field, 'flow_fn_arg_return_string__elem': flow_fn_arg_return_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_fn_arg_return__mixin': flow_fn_arg_return__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_fn_arg_return_string__mixin': flow_fn_arg_return_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
