import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Fiflow_mixin_twice__call {
  int pass(int v) {
    p('fixture.dart:14:7 Fiflow_mixin_twice__call.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__call on Fiflow_mixin_twice__call {
  int pass(int v) {
    p('fixture.dart:21:7 Seflow_mixin_twice__call.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__call with Fiflow_mixin_twice__call, Seflow_mixin_twice__call {}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:29:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__call();
  final r = h.pass(a);
  return r;
}

void flow_mixin_twice__call() {
  p('fixture.dart:38:6 flow_mixin_twice__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

mixin Fiflow_mixin_twice__generic {
  int pass(int v) {
    p('fixture.dart:46:7 Fiflow_mixin_twice__generic.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__generic on Fiflow_mixin_twice__generic {
  int pass(int v) {
    p('fixture.dart:53:7 Seflow_mixin_twice__generic.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__generic with Fiflow_mixin_twice__generic, Seflow_mixin_twice__generic {}

void flow_mixin_twice__generic() {
  p('fixture.dart:61:6 flow_mixin_twice__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:68:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__generic();
  final r = h.pass(a);
  return r;
}

mixin Fiflow_mixin_twice__file {
  int pass(int v) {
    p('fixture.dart:79:7 Fiflow_mixin_twice__file.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__file on Fiflow_mixin_twice__file {
  int pass(int v) {
    p('fixture.dart:86:7 Seflow_mixin_twice__file.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__file with Fiflow_mixin_twice__file, Seflow_mixin_twice__file {}

void flow_mixin_twice__file() {
  p('fixture.dart:94:6 flow_mixin_twice__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_mixin_twice__pkg() {
  p('fixture.dart:101:6 flow_mixin_twice__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

mixin Fiflow_mixin_twice__closure {
  int pass(int v) {
    p('fixture.dart:109:7 Fiflow_mixin_twice__closure.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__closure on Fiflow_mixin_twice__closure {
  int pass(int v) {
    p('fixture.dart:116:7 Seflow_mixin_twice__closure.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__closure with Fiflow_mixin_twice__closure, Seflow_mixin_twice__closure {}

void flow_mixin_twice__closure() {
  p('fixture.dart:124:6 flow_mixin_twice__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:127:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

mixin Fiflow_mixin_twice__iface {
  int pass(int v) {
    p('fixture.dart:140:7 Fiflow_mixin_twice__iface.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__iface on Fiflow_mixin_twice__iface {
  int pass(int v) {
    p('fixture.dart:147:7 Seflow_mixin_twice__iface.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__iface with Fiflow_mixin_twice__iface, Seflow_mixin_twice__iface {}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:160:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__iface();
    final r = h.pass(a);
    return r;
  }
}

void flow_mixin_twice__iface() {
  p('fixture.dart:170:6 flow_mixin_twice__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

mixin Fiflow_mixin_twice__field {
  int pass(int v) {
    p('fixture.dart:179:7 Fiflow_mixin_twice__field.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__field on Fiflow_mixin_twice__field {
  int pass(int v) {
    p('fixture.dart:186:7 Seflow_mixin_twice__field.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__field with Fiflow_mixin_twice__field, Seflow_mixin_twice__field {}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:197:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void flow_mixin_twice__field() {
  p('fixture.dart:207:6 flow_mixin_twice__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

mixin Fiflow_mixin_twice__elem {
  int pass(int v) {
    p('fixture.dart:217:7 Fiflow_mixin_twice__elem.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__elem on Fiflow_mixin_twice__elem {
  int pass(int v) {
    p('fixture.dart:224:7 Seflow_mixin_twice__elem.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__elem with Fiflow_mixin_twice__elem, Seflow_mixin_twice__elem {}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:232:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__elem();
  final r = h.pass(a);
  return <int>[r];
}

void flow_mixin_twice__elem() {
  p('fixture.dart:241:6 flow_mixin_twice__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin Fictrl_1__call {
  int pass(int v) {
    p('fixture.dart:250:7 Fictrl_1__call.pass');
    return v;
  }
}

mixin Sectrl_1__call on Fictrl_1__call {
  int pass(int v) {
    p('fixture.dart:257:7 Sectrl_1__call.pass');
    return super.pass(v);
  }
}

class Htctrl_1__call with Fictrl_1__call, Sectrl_1__call {}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:265:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__call();
  final r = h.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:274:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

mixin Fictrl_1__generic {
  int pass(int v) {
    p('fixture.dart:282:7 Fictrl_1__generic.pass');
    return v;
  }
}

mixin Sectrl_1__generic on Fictrl_1__generic {
  int pass(int v) {
    p('fixture.dart:289:7 Sectrl_1__generic.pass');
    return super.pass(v);
  }
}

class Htctrl_1__generic with Fictrl_1__generic, Sectrl_1__generic {}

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
  final h = Htctrl_1__generic();
  final r = h.pass(a);
  return r;
}

mixin Fictrl_1__file {
  int pass(int v) {
    p('fixture.dart:315:7 Fictrl_1__file.pass');
    return v;
  }
}

mixin Sectrl_1__file on Fictrl_1__file {
  int pass(int v) {
    p('fixture.dart:322:7 Sectrl_1__file.pass');
    return super.pass(v);
  }
}

class Htctrl_1__file with Fictrl_1__file, Sectrl_1__file {}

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

mixin Fictrl_1__closure {
  int pass(int v) {
    p('fixture.dart:345:7 Fictrl_1__closure.pass');
    return v;
  }
}

mixin Sectrl_1__closure on Fictrl_1__closure {
  int pass(int v) {
    p('fixture.dart:352:7 Sectrl_1__closure.pass');
    return super.pass(v);
  }
}

class Htctrl_1__closure with Fictrl_1__closure, Sectrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:360:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:363:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

mixin Fictrl_1__iface {
  int pass(int v) {
    p('fixture.dart:376:7 Fictrl_1__iface.pass');
    return v;
  }
}

mixin Sectrl_1__iface on Fictrl_1__iface {
  int pass(int v) {
    p('fixture.dart:383:7 Sectrl_1__iface.pass');
    return super.pass(v);
  }
}

class Htctrl_1__iface with Fictrl_1__iface, Sectrl_1__iface {}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:396:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__iface();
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

mixin Fictrl_1__field {
  int pass(int v) {
    p('fixture.dart:415:7 Fictrl_1__field.pass');
    return v;
  }
}

mixin Sectrl_1__field on Fictrl_1__field {
  int pass(int v) {
    p('fixture.dart:422:7 Sectrl_1__field.pass');
    return super.pass(v);
  }
}

class Htctrl_1__field with Fictrl_1__field, Sectrl_1__field {}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:433:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__field();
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

mixin Fictrl_1__elem {
  int pass(int v) {
    p('fixture.dart:453:7 Fictrl_1__elem.pass');
    return v;
  }
}

mixin Sectrl_1__elem on Fictrl_1__elem {
  int pass(int v) {
    p('fixture.dart:460:7 Sectrl_1__elem.pass');
    return super.pass(v);
  }
}

class Htctrl_1__elem with Fictrl_1__elem, Sectrl_1__elem {}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:468:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__elem();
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

mixin Fiflow_mixin_twice__mixin {
  int pass(int v) {
    p('fixture.dart:486:7 Fiflow_mixin_twice__mixin.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__mixin on Fiflow_mixin_twice__mixin {
  int pass(int v) {
    p('fixture.dart:493:7 Seflow_mixin_twice__mixin.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__mixin with Fiflow_mixin_twice__mixin, Seflow_mixin_twice__mixin {}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:502:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__mixin();
    final r = h.pass(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_twice__mixin() {
  p('fixture.dart:514:6 flow_mixin_twice__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin Fictrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:523:7 Fictrl_1__mixin.pass');
    return v;
  }
}

mixin Sectrl_1__mixin on Fictrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:530:7 Sectrl_1__mixin.pass');
    return super.pass(v);
  }
}

class Htctrl_1__mixin with Fictrl_1__mixin, Sectrl_1__mixin {}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:539:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__mixin();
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

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_twice__call': flow_mixin_twice__call, 'flow_mixin_twice__generic': flow_mixin_twice__generic, 'flow_mixin_twice__file': flow_mixin_twice__file, 'flow_mixin_twice__pkg': flow_mixin_twice__pkg, 'flow_mixin_twice__closure': flow_mixin_twice__closure, 'flow_mixin_twice__iface': flow_mixin_twice__iface, 'flow_mixin_twice__field': flow_mixin_twice__field, 'flow_mixin_twice__elem': flow_mixin_twice__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_twice__mixin': flow_mixin_twice__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
