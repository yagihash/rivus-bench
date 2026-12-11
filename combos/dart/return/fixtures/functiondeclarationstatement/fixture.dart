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
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:18:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

void flow_localfn_capture__call() {
  p('fixture.dart:26:6 flow_localfn_capture__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_localfn_capture__generic() {
  p('fixture.dart:33:6 flow_localfn_capture__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:46:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

void flow_localfn_capture__file() {
  p('fixture.dart:54:6 flow_localfn_capture__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_localfn_capture__pkg() {
  p('fixture.dart:61:6 flow_localfn_capture__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_localfn_capture__closure() {
  p('fixture.dart:68:6 flow_localfn_capture__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:76:9 pick');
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
    p('fixture.dart:92:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:97:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  }
}

void flow_localfn_capture__iface() {
  p('fixture.dart:106:6 flow_localfn_capture__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:117:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:122:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    this.f = r;
  }
}

void flow_localfn_capture__field() {
  p('fixture.dart:131:6 flow_localfn_capture__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:140:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:145:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return <int>[r];
}

void flow_localfn_capture__elem() {
  p('fixture.dart:153:6 flow_localfn_capture__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:161:5 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:166:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:174:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:181:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:188:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:194:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

void ctrl_1__file() {
  p('fixture.dart:202:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:209:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:216:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:219:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:224:9 pick');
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
    p('fixture.dart:240:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:245:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:254:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:265:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:270:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:279:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:288:11 ctxElemC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:293:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:301:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:310:7 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:315:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_localfn_capture__mixin() {
  p('fixture.dart:326:6 flow_localfn_capture__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:335:7 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:340:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:351:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture__call': flow_localfn_capture__call, 'flow_localfn_capture__generic': flow_localfn_capture__generic, 'flow_localfn_capture__file': flow_localfn_capture__file, 'flow_localfn_capture__pkg': flow_localfn_capture__pkg, 'flow_localfn_capture__closure': flow_localfn_capture__closure, 'flow_localfn_capture__iface': flow_localfn_capture__iface, 'flow_localfn_capture__field': flow_localfn_capture__field, 'flow_localfn_capture__elem': flow_localfn_capture__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_localfn_capture__mixin': flow_localfn_capture__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
