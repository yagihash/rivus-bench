import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Boflow_mixin_on__call {
  int core(int v) {
    p('fixture.dart:14:7 Boflow_mixin_on__call.core');
    return v;
  }
}

mixin Rcflow_mixin_on__call on Boflow_mixin_on__call {
  int reach(int v) {
    p('fixture.dart:21:7 Rcflow_mixin_on__call.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__call extends Boflow_mixin_on__call with Rcflow_mixin_on__call {}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:29:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__call();
  final r = h.reach(a);
  return r;
}

void flow_mixin_on__call() {
  p('fixture.dart:38:6 flow_mixin_on__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Boflow_mixin_on__generic {
  int core(int v) {
    p('fixture.dart:46:7 Boflow_mixin_on__generic.core');
    return v;
  }
}

mixin Rcflow_mixin_on__generic on Boflow_mixin_on__generic {
  int reach(int v) {
    p('fixture.dart:53:7 Rcflow_mixin_on__generic.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__generic extends Boflow_mixin_on__generic with Rcflow_mixin_on__generic {}

void flow_mixin_on__generic() {
  p('fixture.dart:61:6 flow_mixin_on__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:68:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__generic();
  final r = h.reach(a);
  return r;
}

class Boflow_mixin_on__file {
  int core(int v) {
    p('fixture.dart:79:7 Boflow_mixin_on__file.core');
    return v;
  }
}

mixin Rcflow_mixin_on__file on Boflow_mixin_on__file {
  int reach(int v) {
    p('fixture.dart:86:7 Rcflow_mixin_on__file.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__file extends Boflow_mixin_on__file with Rcflow_mixin_on__file {}

void flow_mixin_on__file() {
  p('fixture.dart:94:6 flow_mixin_on__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_mixin_on__pkg() {
  p('fixture.dart:101:6 flow_mixin_on__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Boflow_mixin_on__closure {
  int core(int v) {
    p('fixture.dart:109:7 Boflow_mixin_on__closure.core');
    return v;
  }
}

mixin Rcflow_mixin_on__closure on Boflow_mixin_on__closure {
  int reach(int v) {
    p('fixture.dart:116:7 Rcflow_mixin_on__closure.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__closure extends Boflow_mixin_on__closure with Rcflow_mixin_on__closure {}

void flow_mixin_on__closure() {
  p('fixture.dart:124:6 flow_mixin_on__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:127:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__closure();
    final r = h.reach(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Boflow_mixin_on__iface {
  int core(int v) {
    p('fixture.dart:140:7 Boflow_mixin_on__iface.core');
    return v;
  }
}

mixin Rcflow_mixin_on__iface on Boflow_mixin_on__iface {
  int reach(int v) {
    p('fixture.dart:147:7 Rcflow_mixin_on__iface.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__iface extends Boflow_mixin_on__iface with Rcflow_mixin_on__iface {}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:160:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__iface();
    final r = h.reach(a);
    return r;
  }
}

void flow_mixin_on__iface() {
  p('fixture.dart:170:6 flow_mixin_on__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Boflow_mixin_on__field {
  int core(int v) {
    p('fixture.dart:179:7 Boflow_mixin_on__field.core');
    return v;
  }
}

mixin Rcflow_mixin_on__field on Boflow_mixin_on__field {
  int reach(int v) {
    p('fixture.dart:186:7 Rcflow_mixin_on__field.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__field extends Boflow_mixin_on__field with Rcflow_mixin_on__field {}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__field();
    final r = h.reach(a);
    this.f = r;
  }
}

void flow_mixin_on__field() {
  p('fixture.dart:207:6 flow_mixin_on__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Boflow_mixin_on__elem {
  int core(int v) {
    p('fixture.dart:217:7 Boflow_mixin_on__elem.core');
    return v;
  }
}

mixin Rcflow_mixin_on__elem on Boflow_mixin_on__elem {
  int reach(int v) {
    p('fixture.dart:224:7 Rcflow_mixin_on__elem.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__elem extends Boflow_mixin_on__elem with Rcflow_mixin_on__elem {}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:232:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__elem();
  final r = h.reach(a);
  return <int>[r];
}

void flow_mixin_on__elem() {
  p('fixture.dart:241:6 flow_mixin_on__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Boctrl_1__call {
  int core(int v) {
    p('fixture.dart:250:7 Boctrl_1__call.core');
    return v;
  }
}

mixin Rcctrl_1__call on Boctrl_1__call {
  int reach(int v) {
    p('fixture.dart:257:7 Rcctrl_1__call.reach');
    return core(v);
  }
}

class Hoctrl_1__call extends Boctrl_1__call with Rcctrl_1__call {}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:265:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__call();
  final r = h.reach(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:274:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Boctrl_1__generic {
  int core(int v) {
    p('fixture.dart:282:7 Boctrl_1__generic.core');
    return v;
  }
}

mixin Rcctrl_1__generic on Boctrl_1__generic {
  int reach(int v) {
    p('fixture.dart:289:7 Rcctrl_1__generic.reach');
    return core(v);
  }
}

class Hoctrl_1__generic extends Boctrl_1__generic with Rcctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:297:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:304:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__generic();
  final r = h.reach(a);
  return r;
}

class Boctrl_1__file {
  int core(int v) {
    p('fixture.dart:315:7 Boctrl_1__file.core');
    return v;
  }
}

mixin Rcctrl_1__file on Boctrl_1__file {
  int reach(int v) {
    p('fixture.dart:322:7 Rcctrl_1__file.reach');
    return core(v);
  }
}

class Hoctrl_1__file extends Boctrl_1__file with Rcctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:330:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:337:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Boctrl_1__closure {
  int core(int v) {
    p('fixture.dart:345:7 Boctrl_1__closure.core');
    return v;
  }
}

mixin Rcctrl_1__closure on Boctrl_1__closure {
  int reach(int v) {
    p('fixture.dart:352:7 Rcctrl_1__closure.reach');
    return core(v);
  }
}

class Hoctrl_1__closure extends Boctrl_1__closure with Rcctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:360:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:363:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__closure();
    final r = h.reach(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Boctrl_1__iface {
  int core(int v) {
    p('fixture.dart:376:7 Boctrl_1__iface.core');
    return v;
  }
}

mixin Rcctrl_1__iface on Boctrl_1__iface {
  int reach(int v) {
    p('fixture.dart:383:7 Rcctrl_1__iface.reach');
    return core(v);
  }
}

class Hoctrl_1__iface extends Boctrl_1__iface with Rcctrl_1__iface {}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:396:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__iface();
    final r = h.reach(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:406:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Boctrl_1__field {
  int core(int v) {
    p('fixture.dart:415:7 Boctrl_1__field.core');
    return v;
  }
}

mixin Rcctrl_1__field on Boctrl_1__field {
  int reach(int v) {
    p('fixture.dart:422:7 Rcctrl_1__field.reach');
    return core(v);
  }
}

class Hoctrl_1__field extends Boctrl_1__field with Rcctrl_1__field {}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:433:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__field();
    final r = h.reach(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:443:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Boctrl_1__elem {
  int core(int v) {
    p('fixture.dart:453:7 Boctrl_1__elem.core');
    return v;
  }
}

mixin Rcctrl_1__elem on Boctrl_1__elem {
  int reach(int v) {
    p('fixture.dart:460:7 Rcctrl_1__elem.reach');
    return core(v);
  }
}

class Hoctrl_1__elem extends Boctrl_1__elem with Rcctrl_1__elem {}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:468:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__elem();
  final r = h.reach(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:477:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Boflow_mixin_on__mixin {
  int core(int v) {
    p('fixture.dart:486:7 Boflow_mixin_on__mixin.core');
    return v;
  }
}

mixin Rcflow_mixin_on__mixin on Boflow_mixin_on__mixin {
  int reach(int v) {
    p('fixture.dart:493:7 Rcflow_mixin_on__mixin.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__mixin extends Boflow_mixin_on__mixin with Rcflow_mixin_on__mixin {}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:502:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hoflow_mixin_on__mixin();
    final r = h.reach(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_on__mixin() {
  p('fixture.dart:514:6 flow_mixin_on__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Boctrl_1__mixin {
  int core(int v) {
    p('fixture.dart:523:7 Boctrl_1__mixin.core');
    return v;
  }
}

mixin Rcctrl_1__mixin on Boctrl_1__mixin {
  int reach(int v) {
    p('fixture.dart:530:7 Rcctrl_1__mixin.reach');
    return core(v);
  }
}

class Hoctrl_1__mixin extends Boctrl_1__mixin with Rcctrl_1__mixin {}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:539:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hoctrl_1__mixin();
    final r = h.reach(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:551:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on__call': flow_mixin_on__call, 'flow_mixin_on__generic': flow_mixin_on__generic, 'flow_mixin_on__file': flow_mixin_on__file, 'flow_mixin_on__pkg': flow_mixin_on__pkg, 'flow_mixin_on__closure': flow_mixin_on__closure, 'flow_mixin_on__iface': flow_mixin_on__iface, 'flow_mixin_on__field': flow_mixin_on__field, 'flow_mixin_on__elem': flow_mixin_on__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_on__mixin': flow_mixin_on__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
