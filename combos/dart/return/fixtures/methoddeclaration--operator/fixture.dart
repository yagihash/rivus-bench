import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:15:16 Opflow_operator_receiver_field__call.+');
    return n + o;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__call();
  o.n = a;
  final r = o + b;
  return r;
}

void flow_operator_receiver_field__call() {
  p('fixture.dart:32:6 flow_operator_receiver_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Opflow_operator_receiver_field__generic {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:41:16 Opflow_operator_receiver_field__generic.+');
    return n + o;
  }
}

void flow_operator_receiver_field__generic() {
  p('fixture.dart:47:6 flow_operator_receiver_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:54:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__generic();
  o.n = a;
  final r = o + b;
  return r;
}

class Opflow_operator_receiver_field__file {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:68:16 Opflow_operator_receiver_field__file.+');
    return n + o;
  }
}

void flow_operator_receiver_field__file() {
  p('fixture.dart:74:6 flow_operator_receiver_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_operator_receiver_field__pkg() {
  p('fixture.dart:81:6 flow_operator_receiver_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Opflow_operator_receiver_field__closure {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:90:16 Opflow_operator_receiver_field__closure.+');
    return n + o;
  }
}

void flow_operator_receiver_field__closure() {
  p('fixture.dart:96:6 flow_operator_receiver_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:99:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__closure();
    o.n = a;
    final r = o + b;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Opflow_operator_receiver_field__iface {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:115:16 Opflow_operator_receiver_field__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:126:7 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__iface();
    o.n = a;
    final r = o + b;
    return r;
  }
}

void flow_operator_receiver_field__iface() {
  p('fixture.dart:138:6 flow_operator_receiver_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Opflow_operator_receiver_field__field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:148:16 Opflow_operator_receiver_field__field.+');
    return n + o;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:157:8 CtxBoxE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__field();
    o.n = a;
    final r = o + b;
    this.f = r;
  }
}

void flow_operator_receiver_field__field() {
  p('fixture.dart:169:6 flow_operator_receiver_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Opflow_operator_receiver_field__elem {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:180:16 Opflow_operator_receiver_field__elem.+');
    return n + o;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:186:11 ctxElemE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__elem();
  o.n = a;
  final r = o + b;
  return <int>[r];
}

void flow_operator_receiver_field__elem() {
  p('fixture.dart:197:6 flow_operator_receiver_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Opctrl_1__call {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:207:16 Opctrl_1__call.+');
    return n + o;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:213:5 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__call();
  o.n = a;
  final r = o + b;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:224:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Opctrl_1__generic {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:233:16 Opctrl_1__generic.+');
    return n + o;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:239:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:246:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__generic();
  o.n = a;
  final r = o + b;
  return r;
}

class Opctrl_1__file {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:260:16 Opctrl_1__file.+');
    return n + o;
  }
}

void ctrl_1__file() {
  p('fixture.dart:266:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:273:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Opctrl_1__closure {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:282:16 Opctrl_1__closure.+');
    return n + o;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:288:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:291:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__closure();
    o.n = a;
    final r = o + b;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Opctrl_1__iface {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:307:16 Opctrl_1__iface.+');
    return n + o;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:318:7 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__iface();
    o.n = a;
    final r = o + b;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:330:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Opctrl_1__field {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:340:16 Opctrl_1__field.+');
    return n + o;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:349:8 CtxBoxC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__field();
    o.n = a;
    final r = o + b;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:361:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Opctrl_1__elem {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:372:16 Opctrl_1__elem.+');
    return n + o;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:378:11 ctxElemC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__elem();
  o.n = a;
  final r = o + b;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:389:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Opflow_operator_receiver_field__mixin {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:399:16 Opflow_operator_receiver_field__mixin.+');
    return n + o;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:406:7 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__mixin();
    o.n = a;
    final r = o + b;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_operator_receiver_field__mixin() {
  p('fixture.dart:420:6 flow_operator_receiver_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Opctrl_1__mixin {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:430:16 Opctrl_1__mixin.+');
    return n + o;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:437:7 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__mixin();
    o.n = a;
    final r = o + b;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:451:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__call': flow_operator_receiver_field__call, 'flow_operator_receiver_field__generic': flow_operator_receiver_field__generic, 'flow_operator_receiver_field__file': flow_operator_receiver_field__file, 'flow_operator_receiver_field__pkg': flow_operator_receiver_field__pkg, 'flow_operator_receiver_field__closure': flow_operator_receiver_field__closure, 'flow_operator_receiver_field__iface': flow_operator_receiver_field__iface, 'flow_operator_receiver_field__field': flow_operator_receiver_field__field, 'flow_operator_receiver_field__elem': flow_operator_receiver_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_operator_receiver_field__mixin': flow_operator_receiver_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
