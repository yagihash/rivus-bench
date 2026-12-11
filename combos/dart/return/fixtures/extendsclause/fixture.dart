import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_extends_inherited_field__call {
  int s = 0;
  int take() {
    p('fixture.dart:15:7 Upflow_extends_inherited_field__call.take');
    return s;
  }
}
class Downflow_extends_inherited_field__call extends Upflow_extends_inherited_field__call {}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:22:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__call();
  o.s = a;
  final r = o.take();
  return r;
}

void flow_extends_inherited_field__call() {
  p('fixture.dart:32:6 flow_extends_inherited_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Upflow_extends_inherited_field__generic {
  int s = 0;
  int take() {
    p('fixture.dart:41:7 Upflow_extends_inherited_field__generic.take');
    return s;
  }
}
class Downflow_extends_inherited_field__generic extends Upflow_extends_inherited_field__generic {}

void flow_extends_inherited_field__generic() {
  p('fixture.dart:48:6 flow_extends_inherited_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:55:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__generic();
  o.s = a;
  final r = o.take();
  return r;
}

class Upflow_extends_inherited_field__file {
  int s = 0;
  int take() {
    p('fixture.dart:68:7 Upflow_extends_inherited_field__file.take');
    return s;
  }
}
class Downflow_extends_inherited_field__file extends Upflow_extends_inherited_field__file {}

void flow_extends_inherited_field__file() {
  p('fixture.dart:75:6 flow_extends_inherited_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_extends_inherited_field__pkg() {
  p('fixture.dart:82:6 flow_extends_inherited_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Upflow_extends_inherited_field__closure {
  int s = 0;
  int take() {
    p('fixture.dart:91:7 Upflow_extends_inherited_field__closure.take');
    return s;
  }
}
class Downflow_extends_inherited_field__closure extends Upflow_extends_inherited_field__closure {}

void flow_extends_inherited_field__closure() {
  p('fixture.dart:98:6 flow_extends_inherited_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:101:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__closure();
    o.s = a;
    final r = o.take();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Upflow_extends_inherited_field__iface {
  int s = 0;
  int take() {
    p('fixture.dart:116:7 Upflow_extends_inherited_field__iface.take');
    return s;
  }
}
class Downflow_extends_inherited_field__iface extends Upflow_extends_inherited_field__iface {}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:128:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__iface();
    o.s = a;
    final r = o.take();
    return r;
  }
}

void flow_extends_inherited_field__iface() {
  p('fixture.dart:139:6 flow_extends_inherited_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Upflow_extends_inherited_field__field {
  int s = 0;
  int take() {
    p('fixture.dart:149:7 Upflow_extends_inherited_field__field.take');
    return s;
  }
}
class Downflow_extends_inherited_field__field extends Upflow_extends_inherited_field__field {}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:159:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__field();
    o.s = a;
    final r = o.take();
    this.f = r;
  }
}

void flow_extends_inherited_field__field() {
  p('fixture.dart:170:6 flow_extends_inherited_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Upflow_extends_inherited_field__elem {
  int s = 0;
  int take() {
    p('fixture.dart:181:7 Upflow_extends_inherited_field__elem.take');
    return s;
  }
}
class Downflow_extends_inherited_field__elem extends Upflow_extends_inherited_field__elem {}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:188:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__elem();
  o.s = a;
  final r = o.take();
  return <int>[r];
}

void flow_extends_inherited_field__elem() {
  p('fixture.dart:198:6 flow_extends_inherited_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Upctrl_1__call {
  int s = 0;
  int take() {
    p('fixture.dart:208:7 Upctrl_1__call.take');
    return s;
  }
}
class Downctrl_1__call extends Upctrl_1__call {}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:215:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__call();
  o.s = a;
  final r = o.take();
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:225:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Upctrl_1__generic {
  int s = 0;
  int take() {
    p('fixture.dart:234:7 Upctrl_1__generic.take');
    return s;
  }
}
class Downctrl_1__generic extends Upctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:241:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:248:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__generic();
  o.s = a;
  final r = o.take();
  return r;
}

class Upctrl_1__file {
  int s = 0;
  int take() {
    p('fixture.dart:261:7 Upctrl_1__file.take');
    return s;
  }
}
class Downctrl_1__file extends Upctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:268:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:275:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Upctrl_1__closure {
  int s = 0;
  int take() {
    p('fixture.dart:284:7 Upctrl_1__closure.take');
    return s;
  }
}
class Downctrl_1__closure extends Upctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:291:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:294:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__closure();
    o.s = a;
    final r = o.take();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Upctrl_1__iface {
  int s = 0;
  int take() {
    p('fixture.dart:309:7 Upctrl_1__iface.take');
    return s;
  }
}
class Downctrl_1__iface extends Upctrl_1__iface {}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:321:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__iface();
    o.s = a;
    final r = o.take();
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:332:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Upctrl_1__field {
  int s = 0;
  int take() {
    p('fixture.dart:342:7 Upctrl_1__field.take');
    return s;
  }
}
class Downctrl_1__field extends Upctrl_1__field {}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:352:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__field();
    o.s = a;
    final r = o.take();
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:363:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Upctrl_1__elem {
  int s = 0;
  int take() {
    p('fixture.dart:374:7 Upctrl_1__elem.take');
    return s;
  }
}
class Downctrl_1__elem extends Upctrl_1__elem {}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:381:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__elem();
  o.s = a;
  final r = o.take();
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:391:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Upflow_extends_inherited_field__mixin {
  int s = 0;
  int take() {
    p('fixture.dart:401:7 Upflow_extends_inherited_field__mixin.take');
    return s;
  }
}
class Downflow_extends_inherited_field__mixin extends Upflow_extends_inherited_field__mixin {}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:409:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__mixin();
    o.s = a;
    final r = o.take();
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_extends_inherited_field__mixin() {
  p('fixture.dart:422:6 flow_extends_inherited_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Upctrl_1__mixin {
  int s = 0;
  int take() {
    p('fixture.dart:432:7 Upctrl_1__mixin.take');
    return s;
  }
}
class Downctrl_1__mixin extends Upctrl_1__mixin {}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:440:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__mixin();
    o.s = a;
    final r = o.take();
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:453:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__call': flow_extends_inherited_field__call, 'flow_extends_inherited_field__generic': flow_extends_inherited_field__generic, 'flow_extends_inherited_field__file': flow_extends_inherited_field__file, 'flow_extends_inherited_field__pkg': flow_extends_inherited_field__pkg, 'flow_extends_inherited_field__closure': flow_extends_inherited_field__closure, 'flow_extends_inherited_field__iface': flow_extends_inherited_field__iface, 'flow_extends_inherited_field__field': flow_extends_inherited_field__field, 'flow_extends_inherited_field__elem': flow_extends_inherited_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extends_inherited_field__mixin': flow_extends_inherited_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
