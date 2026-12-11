import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg__call {
  int pass(int x) {
    p('fixture.dart:14:7 Upflow_super_method_arg__call.pass');
    return x;
  }
}
class Downflow_super_method_arg__call extends Upflow_super_method_arg__call {
  @override
  int pass(int x) {
    p('fixture.dart:21:7 Downflow_super_method_arg__call.pass');
    return super.pass(x);
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:27:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__call();
  final r = o.pass(a);
  return r;
}

void flow_super_method_arg__call() {
  p('fixture.dart:36:6 flow_super_method_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Upflow_super_method_arg__generic {
  int pass(int x) {
    p('fixture.dart:44:7 Upflow_super_method_arg__generic.pass');
    return x;
  }
}
class Downflow_super_method_arg__generic extends Upflow_super_method_arg__generic {
  @override
  int pass(int x) {
    p('fixture.dart:51:7 Downflow_super_method_arg__generic.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__generic() {
  p('fixture.dart:57:6 flow_super_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:64:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__generic();
  final r = o.pass(a);
  return r;
}

class Upflow_super_method_arg__file {
  int pass(int x) {
    p('fixture.dart:75:7 Upflow_super_method_arg__file.pass');
    return x;
  }
}
class Downflow_super_method_arg__file extends Upflow_super_method_arg__file {
  @override
  int pass(int x) {
    p('fixture.dart:82:7 Downflow_super_method_arg__file.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__file() {
  p('fixture.dart:88:6 flow_super_method_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_super_method_arg__pkg() {
  p('fixture.dart:95:6 flow_super_method_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Upflow_super_method_arg__closure {
  int pass(int x) {
    p('fixture.dart:103:7 Upflow_super_method_arg__closure.pass');
    return x;
  }
}
class Downflow_super_method_arg__closure extends Upflow_super_method_arg__closure {
  @override
  int pass(int x) {
    p('fixture.dart:110:7 Downflow_super_method_arg__closure.pass');
    return super.pass(x);
  }
}

void flow_super_method_arg__closure() {
  p('fixture.dart:116:6 flow_super_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:119:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__closure();
    final r = o.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Upflow_super_method_arg__iface {
  int pass(int x) {
    p('fixture.dart:132:7 Upflow_super_method_arg__iface.pass');
    return x;
  }
}
class Downflow_super_method_arg__iface extends Upflow_super_method_arg__iface {
  @override
  int pass(int x) {
    p('fixture.dart:139:7 Downflow_super_method_arg__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:150:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__iface();
    final r = o.pass(a);
    return r;
  }
}

void flow_super_method_arg__iface() {
  p('fixture.dart:160:6 flow_super_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Upflow_super_method_arg__field {
  int pass(int x) {
    p('fixture.dart:169:7 Upflow_super_method_arg__field.pass');
    return x;
  }
}
class Downflow_super_method_arg__field extends Upflow_super_method_arg__field {
  @override
  int pass(int x) {
    p('fixture.dart:176:7 Downflow_super_method_arg__field.pass');
    return super.pass(x);
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:185:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__field();
    final r = o.pass(a);
    this.f = r;
  }
}

void flow_super_method_arg__field() {
  p('fixture.dart:195:6 flow_super_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Upflow_super_method_arg__elem {
  int pass(int x) {
    p('fixture.dart:205:7 Upflow_super_method_arg__elem.pass');
    return x;
  }
}
class Downflow_super_method_arg__elem extends Upflow_super_method_arg__elem {
  @override
  int pass(int x) {
    p('fixture.dart:212:7 Downflow_super_method_arg__elem.pass');
    return super.pass(x);
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:218:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__elem();
  final r = o.pass(a);
  return <int>[r];
}

void flow_super_method_arg__elem() {
  p('fixture.dart:227:6 flow_super_method_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Upctrl_1__call {
  int pass(int x) {
    p('fixture.dart:236:7 Upctrl_1__call.pass');
    return x;
  }
}
class Downctrl_1__call extends Upctrl_1__call {
  @override
  int pass(int x) {
    p('fixture.dart:243:7 Downctrl_1__call.pass');
    return super.pass(x);
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:249:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__call();
  final r = o.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:258:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Upctrl_1__generic {
  int pass(int x) {
    p('fixture.dart:266:7 Upctrl_1__generic.pass');
    return x;
  }
}
class Downctrl_1__generic extends Upctrl_1__generic {
  @override
  int pass(int x) {
    p('fixture.dart:273:7 Downctrl_1__generic.pass');
    return super.pass(x);
  }
}

void ctrl_1__generic() {
  p('fixture.dart:279:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:286:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__generic();
  final r = o.pass(a);
  return r;
}

class Upctrl_1__file {
  int pass(int x) {
    p('fixture.dart:297:7 Upctrl_1__file.pass');
    return x;
  }
}
class Downctrl_1__file extends Upctrl_1__file {
  @override
  int pass(int x) {
    p('fixture.dart:304:7 Downctrl_1__file.pass');
    return super.pass(x);
  }
}

void ctrl_1__file() {
  p('fixture.dart:310:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:317:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Upctrl_1__closure {
  int pass(int x) {
    p('fixture.dart:325:7 Upctrl_1__closure.pass');
    return x;
  }
}
class Downctrl_1__closure extends Upctrl_1__closure {
  @override
  int pass(int x) {
    p('fixture.dart:332:7 Downctrl_1__closure.pass');
    return super.pass(x);
  }
}

void ctrl_1__closure() {
  p('fixture.dart:338:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:341:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__closure();
    final r = o.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Upctrl_1__iface {
  int pass(int x) {
    p('fixture.dart:354:7 Upctrl_1__iface.pass');
    return x;
  }
}
class Downctrl_1__iface extends Upctrl_1__iface {
  @override
  int pass(int x) {
    p('fixture.dart:361:7 Downctrl_1__iface.pass');
    return super.pass(x);
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:372:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__iface();
    final r = o.pass(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:382:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Upctrl_1__field {
  int pass(int x) {
    p('fixture.dart:391:7 Upctrl_1__field.pass');
    return x;
  }
}
class Downctrl_1__field extends Upctrl_1__field {
  @override
  int pass(int x) {
    p('fixture.dart:398:7 Downctrl_1__field.pass');
    return super.pass(x);
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:407:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__field();
    final r = o.pass(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:417:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Upctrl_1__elem {
  int pass(int x) {
    p('fixture.dart:427:7 Upctrl_1__elem.pass');
    return x;
  }
}
class Downctrl_1__elem extends Upctrl_1__elem {
  @override
  int pass(int x) {
    p('fixture.dart:434:7 Downctrl_1__elem.pass');
    return super.pass(x);
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:440:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__elem();
  final r = o.pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:449:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Upflow_super_method_arg__mixin {
  int pass(int x) {
    p('fixture.dart:458:7 Upflow_super_method_arg__mixin.pass');
    return x;
  }
}
class Downflow_super_method_arg__mixin extends Upflow_super_method_arg__mixin {
  @override
  int pass(int x) {
    p('fixture.dart:465:7 Downflow_super_method_arg__mixin.pass');
    return super.pass(x);
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:472:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__mixin();
    final r = o.pass(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_super_method_arg__mixin() {
  p('fixture.dart:484:6 flow_super_method_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Upctrl_1__mixin {
  int pass(int x) {
    p('fixture.dart:493:7 Upctrl_1__mixin.pass');
    return x;
  }
}
class Downctrl_1__mixin extends Upctrl_1__mixin {
  @override
  int pass(int x) {
    p('fixture.dart:500:7 Downctrl_1__mixin.pass');
    return super.pass(x);
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:507:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__mixin();
    final r = o.pass(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:519:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__call': flow_super_method_arg__call, 'flow_super_method_arg__generic': flow_super_method_arg__generic, 'flow_super_method_arg__file': flow_super_method_arg__file, 'flow_super_method_arg__pkg': flow_super_method_arg__pkg, 'flow_super_method_arg__closure': flow_super_method_arg__closure, 'flow_super_method_arg__iface': flow_super_method_arg__iface, 'flow_super_method_arg__field': flow_super_method_arg__field, 'flow_super_method_arg__elem': flow_super_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_super_method_arg__mixin': flow_super_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
