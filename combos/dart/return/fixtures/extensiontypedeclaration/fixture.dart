import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

extension type Mtflow_extension_type_arg__call(int n) implements int {
  int doubled() {
    p('fixture.dart:14:7 Mtflow_extension_type_arg__call.doubled');
    return n + n;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:20:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__call(a);
  final r = m.doubled();
  return r;
}

void flow_extension_type_arg__call() {
  p('fixture.dart:29:6 flow_extension_type_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

extension type Mtflow_extension_type_arg__generic(int n) implements int {
  int doubled() {
    p('fixture.dart:37:7 Mtflow_extension_type_arg__generic.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__generic() {
  p('fixture.dart:43:6 flow_extension_type_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:50:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__generic(a);
  final r = m.doubled();
  return r;
}

extension type Mtflow_extension_type_arg__file(int n) implements int {
  int doubled() {
    p('fixture.dart:61:7 Mtflow_extension_type_arg__file.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__file() {
  p('fixture.dart:67:6 flow_extension_type_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_extension_type_arg__pkg() {
  p('fixture.dart:74:6 flow_extension_type_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

extension type Mtflow_extension_type_arg__closure(int n) implements int {
  int doubled() {
    p('fixture.dart:82:7 Mtflow_extension_type_arg__closure.doubled');
    return n + n;
  }
}

void flow_extension_type_arg__closure() {
  p('fixture.dart:88:6 flow_extension_type_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:91:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__closure(a);
    final r = m.doubled();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

extension type Mtflow_extension_type_arg__iface(int n) implements int {
  int doubled() {
    p('fixture.dart:104:7 Mtflow_extension_type_arg__iface.doubled');
    return n + n;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:115:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__iface(a);
    final r = m.doubled();
    return r;
  }
}

void flow_extension_type_arg__iface() {
  p('fixture.dart:125:6 flow_extension_type_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

extension type Mtflow_extension_type_arg__field(int n) implements int {
  int doubled() {
    p('fixture.dart:134:7 Mtflow_extension_type_arg__field.doubled');
    return n + n;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:143:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__field(a);
    final r = m.doubled();
    this.f = r;
  }
}

void flow_extension_type_arg__field() {
  p('fixture.dart:153:6 flow_extension_type_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

extension type Mtflow_extension_type_arg__elem(int n) implements int {
  int doubled() {
    p('fixture.dart:163:7 Mtflow_extension_type_arg__elem.doubled');
    return n + n;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:169:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__elem(a);
  final r = m.doubled();
  return <int>[r];
}

void flow_extension_type_arg__elem() {
  p('fixture.dart:178:6 flow_extension_type_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

extension type Mtctrl_1__call(int n) implements int {
  int doubled() {
    p('fixture.dart:187:7 Mtctrl_1__call.doubled');
    return n + n;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:193:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__call(a);
  final r = m.doubled();
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:202:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

extension type Mtctrl_1__generic(int n) implements int {
  int doubled() {
    p('fixture.dart:210:7 Mtctrl_1__generic.doubled');
    return n + n;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:216:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:223:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__generic(a);
  final r = m.doubled();
  return r;
}

extension type Mtctrl_1__file(int n) implements int {
  int doubled() {
    p('fixture.dart:234:7 Mtctrl_1__file.doubled');
    return n + n;
  }
}

void ctrl_1__file() {
  p('fixture.dart:240:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:247:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

extension type Mtctrl_1__closure(int n) implements int {
  int doubled() {
    p('fixture.dart:255:7 Mtctrl_1__closure.doubled');
    return n + n;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:261:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:264:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__closure(a);
    final r = m.doubled();
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

extension type Mtctrl_1__iface(int n) implements int {
  int doubled() {
    p('fixture.dart:277:7 Mtctrl_1__iface.doubled');
    return n + n;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:288:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__iface(a);
    final r = m.doubled();
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:298:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

extension type Mtctrl_1__field(int n) implements int {
  int doubled() {
    p('fixture.dart:307:7 Mtctrl_1__field.doubled');
    return n + n;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:316:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__field(a);
    final r = m.doubled();
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:326:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

extension type Mtctrl_1__elem(int n) implements int {
  int doubled() {
    p('fixture.dart:336:7 Mtctrl_1__elem.doubled');
    return n + n;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:342:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__elem(a);
  final r = m.doubled();
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:351:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

extension type Mtflow_extension_type_arg__mixin(int n) implements int {
  int doubled() {
    p('fixture.dart:360:7 Mtflow_extension_type_arg__mixin.doubled');
    return n + n;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:367:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__mixin(a);
    final r = m.doubled();
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_extension_type_arg__mixin() {
  p('fixture.dart:379:6 flow_extension_type_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

extension type Mtctrl_1__mixin(int n) implements int {
  int doubled() {
    p('fixture.dart:388:7 Mtctrl_1__mixin.doubled');
    return n + n;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:395:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__mixin(a);
    final r = m.doubled();
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:407:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_type_arg__call': flow_extension_type_arg__call, 'flow_extension_type_arg__generic': flow_extension_type_arg__generic, 'flow_extension_type_arg__file': flow_extension_type_arg__file, 'flow_extension_type_arg__pkg': flow_extension_type_arg__pkg, 'flow_extension_type_arg__closure': flow_extension_type_arg__closure, 'flow_extension_type_arg__iface': flow_extension_type_arg__iface, 'flow_extension_type_arg__field': flow_extension_type_arg__field, 'flow_extension_type_arg__elem': flow_extension_type_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extension_type_arg__mixin': flow_extension_type_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
