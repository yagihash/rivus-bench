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
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:18:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void flow_localfn_capture__call() {
  p('fixture.dart:26:6 flow_localfn_capture__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_localfn_capture__generic() {
  p('fixture.dart:32:6 flow_localfn_capture__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:44:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void flow_localfn_capture__file() {
  p('fixture.dart:52:6 flow_localfn_capture__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_localfn_capture__pkg() {
  p('fixture.dart:58:6 flow_localfn_capture__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_localfn_capture__closure() {
  p('fixture.dart:64:6 flow_localfn_capture__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:72:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:87:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:92:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

void flow_localfn_capture__iface() {
  p('fixture.dart:101:6 flow_localfn_capture__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_localfn_capture__field() {
  p('fixture.dart:112:6 flow_localfn_capture__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:121:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void flow_localfn_capture__elem() {
  p('fixture.dart:129:6 flow_localfn_capture__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:137:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:145:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:150:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:158:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:164:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:170:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:176:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:184:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:190:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:196:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:199:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:204:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:219:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:224:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:233:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:244:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:253:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:261:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:269:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:277:6 ctxCallSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:282:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void flow_localfn_capture_string__call() {
  p('fixture.dart:290:6 flow_localfn_capture_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_localfn_capture_string__generic() {
  p('fixture.dart:296:6 flow_localfn_capture_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:302:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:308:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void flow_localfn_capture_string__file() {
  p('fixture.dart:316:6 flow_localfn_capture_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_localfn_capture_string__pkg() {
  p('fixture.dart:322:6 flow_localfn_capture_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_localfn_capture_string__closure() {
  p('fixture.dart:328:6 flow_localfn_capture_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:331:17 func-lit');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    String pick(String v) {
      p('fixture.dart:336:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:351:8 CtxImplSE.run');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    String pick(String v) {
      p('fixture.dart:356:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  }
}

void flow_localfn_capture_string__iface() {
  p('fixture.dart:365:6 flow_localfn_capture_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_localfn_capture_string__field() {
  p('fixture.dart:376:6 flow_localfn_capture_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:385:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void flow_localfn_capture_string__elem() {
  p('fixture.dart:393:6 flow_localfn_capture_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:401:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:409:6 ctxCallSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:414:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:422:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:428:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:434:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:440:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void ctrl_2__file() {
  p('fixture.dart:448:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:454:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:460:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:463:17 func-lit');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    String pick(String v) {
      p('fixture.dart:468:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:483:8 CtxImplSC.run');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    String pick(String v) {
      p('fixture.dart:488:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:497:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:508:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:517:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:525:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:533:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:542:8 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:547:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_localfn_capture__mixin() {
  p('fixture.dart:558:6 flow_localfn_capture__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:566:8 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:571:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:582:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:590:8 CtxMixinSE.run');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    String pick(String v) {
      p('fixture.dart:595:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_localfn_capture_string__mixin() {
  p('fixture.dart:606:6 flow_localfn_capture_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:614:8 CtxMixinSC.run');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    String pick(String v) {
      p('fixture.dart:619:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:630:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture__call': flow_localfn_capture__call, 'flow_localfn_capture__generic': flow_localfn_capture__generic, 'flow_localfn_capture__file': flow_localfn_capture__file, 'flow_localfn_capture__pkg': flow_localfn_capture__pkg, 'flow_localfn_capture__closure': flow_localfn_capture__closure, 'flow_localfn_capture__iface': flow_localfn_capture__iface, 'flow_localfn_capture__field': flow_localfn_capture__field, 'flow_localfn_capture__elem': flow_localfn_capture__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_localfn_capture_string__call': flow_localfn_capture_string__call, 'flow_localfn_capture_string__generic': flow_localfn_capture_string__generic, 'flow_localfn_capture_string__file': flow_localfn_capture_string__file, 'flow_localfn_capture_string__pkg': flow_localfn_capture_string__pkg, 'flow_localfn_capture_string__closure': flow_localfn_capture_string__closure, 'flow_localfn_capture_string__iface': flow_localfn_capture_string__iface, 'flow_localfn_capture_string__field': flow_localfn_capture_string__field, 'flow_localfn_capture_string__elem': flow_localfn_capture_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_localfn_capture__mixin': flow_localfn_capture__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_localfn_capture_string__mixin': flow_localfn_capture_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
