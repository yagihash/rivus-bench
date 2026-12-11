import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_mixin_on_super_arg__call {
  int pass(int v) {
    p('fixture.dart:14:7 Bsflow_mixin_on_super_arg__call.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__call on Bsflow_mixin_on_super_arg__call {
  int pass(int v) {
    p('fixture.dart:21:7 Moflow_mixin_on_super_arg__call.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__call extends Bsflow_mixin_on_super_arg__call with Moflow_mixin_on_super_arg__call {}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:29:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__call();
  final r = h.pass(a);
  return r;
}

void flow_mixin_on_super_arg__call() {
  p('fixture.dart:38:6 flow_mixin_on_super_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:46:7 Bsflow_mixin_on_super_arg__generic.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__generic on Bsflow_mixin_on_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:53:7 Moflow_mixin_on_super_arg__generic.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__generic extends Bsflow_mixin_on_super_arg__generic with Moflow_mixin_on_super_arg__generic {}

void flow_mixin_on_super_arg__generic() {
  p('fixture.dart:61:6 flow_mixin_on_super_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:68:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__generic();
  final r = h.pass(a);
  return r;
}

class Bsflow_mixin_on_super_arg__file {
  int pass(int v) {
    p('fixture.dart:79:7 Bsflow_mixin_on_super_arg__file.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__file on Bsflow_mixin_on_super_arg__file {
  int pass(int v) {
    p('fixture.dart:86:7 Moflow_mixin_on_super_arg__file.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__file extends Bsflow_mixin_on_super_arg__file with Moflow_mixin_on_super_arg__file {}

void flow_mixin_on_super_arg__file() {
  p('fixture.dart:94:6 flow_mixin_on_super_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_mixin_on_super_arg__pkg() {
  p('fixture.dart:101:6 flow_mixin_on_super_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:109:7 Bsflow_mixin_on_super_arg__closure.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__closure on Bsflow_mixin_on_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:116:7 Moflow_mixin_on_super_arg__closure.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__closure extends Bsflow_mixin_on_super_arg__closure with Moflow_mixin_on_super_arg__closure {}

void flow_mixin_on_super_arg__closure() {
  p('fixture.dart:124:6 flow_mixin_on_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:127:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:140:7 Bsflow_mixin_on_super_arg__iface.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__iface on Bsflow_mixin_on_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:147:7 Moflow_mixin_on_super_arg__iface.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__iface extends Bsflow_mixin_on_super_arg__iface with Moflow_mixin_on_super_arg__iface {}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:160:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__iface();
    final r = h.pass(a);
    return r;
  }
}

void flow_mixin_on_super_arg__iface() {
  p('fixture.dart:170:6 flow_mixin_on_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Bsflow_mixin_on_super_arg__field {
  int pass(int v) {
    p('fixture.dart:179:7 Bsflow_mixin_on_super_arg__field.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__field on Bsflow_mixin_on_super_arg__field {
  int pass(int v) {
    p('fixture.dart:186:7 Moflow_mixin_on_super_arg__field.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__field extends Bsflow_mixin_on_super_arg__field with Moflow_mixin_on_super_arg__field {}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void flow_mixin_on_super_arg__field() {
  p('fixture.dart:207:6 flow_mixin_on_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:217:7 Bsflow_mixin_on_super_arg__elem.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__elem on Bsflow_mixin_on_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:224:7 Moflow_mixin_on_super_arg__elem.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__elem extends Bsflow_mixin_on_super_arg__elem with Moflow_mixin_on_super_arg__elem {}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:232:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__elem();
  final r = h.pass(a);
  return <int>[r];
}

void flow_mixin_on_super_arg__elem() {
  p('fixture.dart:241:6 flow_mixin_on_super_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:250:7 Bsctrl_1__call.pass');
    return v;
  }
}

mixin Moctrl_1__call on Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:257:7 Moctrl_1__call.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__call extends Bsctrl_1__call with Moctrl_1__call {}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:265:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__call();
  final r = h.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:274:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:282:7 Bsctrl_1__generic.pass');
    return v;
  }
}

mixin Moctrl_1__generic on Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:289:7 Moctrl_1__generic.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__generic extends Bsctrl_1__generic with Moctrl_1__generic {}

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
  final h = Hsctrl_1__generic();
  final r = h.pass(a);
  return r;
}

class Bsctrl_1__file {
  int pass(int v) {
    p('fixture.dart:315:7 Bsctrl_1__file.pass');
    return v;
  }
}

mixin Moctrl_1__file on Bsctrl_1__file {
  int pass(int v) {
    p('fixture.dart:322:7 Moctrl_1__file.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__file extends Bsctrl_1__file with Moctrl_1__file {}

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

class Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:345:7 Bsctrl_1__closure.pass');
    return v;
  }
}

mixin Moctrl_1__closure on Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:352:7 Moctrl_1__closure.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__closure extends Bsctrl_1__closure with Moctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:360:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:363:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:376:7 Bsctrl_1__iface.pass');
    return v;
  }
}

mixin Moctrl_1__iface on Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:383:7 Moctrl_1__iface.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__iface extends Bsctrl_1__iface with Moctrl_1__iface {}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:396:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__iface();
    final r = h.pass(a);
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

class Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:415:7 Bsctrl_1__field.pass');
    return v;
  }
}

mixin Moctrl_1__field on Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:422:7 Moctrl_1__field.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__field extends Bsctrl_1__field with Moctrl_1__field {}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:433:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__field();
    final r = h.pass(a);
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

class Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:453:7 Bsctrl_1__elem.pass');
    return v;
  }
}

mixin Moctrl_1__elem on Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:460:7 Moctrl_1__elem.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__elem extends Bsctrl_1__elem with Moctrl_1__elem {}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:468:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__elem();
  final r = h.pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:477:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__mixin {
  int pass(int v) {
    p('fixture.dart:486:7 Bsflow_mixin_on_super_arg__mixin.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__mixin on Bsflow_mixin_on_super_arg__mixin {
  int pass(int v) {
    p('fixture.dart:493:7 Moflow_mixin_on_super_arg__mixin.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__mixin extends Bsflow_mixin_on_super_arg__mixin with Moflow_mixin_on_super_arg__mixin {}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:502:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__mixin();
    final r = h.pass(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_on_super_arg__mixin() {
  p('fixture.dart:514:6 flow_mixin_on_super_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Bsctrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:523:7 Bsctrl_1__mixin.pass');
    return v;
  }
}

mixin Moctrl_1__mixin on Bsctrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:530:7 Moctrl_1__mixin.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__mixin extends Bsctrl_1__mixin with Moctrl_1__mixin {}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:539:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__mixin();
    final r = h.pass(a);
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

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on_super_arg__call': flow_mixin_on_super_arg__call, 'flow_mixin_on_super_arg__generic': flow_mixin_on_super_arg__generic, 'flow_mixin_on_super_arg__file': flow_mixin_on_super_arg__file, 'flow_mixin_on_super_arg__pkg': flow_mixin_on_super_arg__pkg, 'flow_mixin_on_super_arg__closure': flow_mixin_on_super_arg__closure, 'flow_mixin_on_super_arg__iface': flow_mixin_on_super_arg__iface, 'flow_mixin_on_super_arg__field': flow_mixin_on_super_arg__field, 'flow_mixin_on_super_arg__elem': flow_mixin_on_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_on_super_arg__mixin': flow_mixin_on_super_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
