import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Stflow_setter_arg_field__call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:15:7 Stflow_setter_arg_field__call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:19:11 Stflow_setter_arg_field__call.s');
    return _s;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:25:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__call();
  o.s = a;
  final r = o.s;
  return r;
}

void flow_setter_arg_field__call() {
  p('fixture.dart:35:6 flow_setter_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Stflow_setter_arg_field__generic {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:44:7 Stflow_setter_arg_field__generic.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:48:11 Stflow_setter_arg_field__generic.s');
    return _s;
  }
}

void flow_setter_arg_field__generic() {
  p('fixture.dart:54:6 flow_setter_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__generic();
  o.s = a;
  final r = o.s;
  return r;
}

class Stflow_setter_arg_field__file {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:74:7 Stflow_setter_arg_field__file.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:78:11 Stflow_setter_arg_field__file.s');
    return _s;
  }
}

void flow_setter_arg_field__file() {
  p('fixture.dart:84:6 flow_setter_arg_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_setter_arg_field__pkg() {
  p('fixture.dart:91:6 flow_setter_arg_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Stflow_setter_arg_field__closure {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:100:7 Stflow_setter_arg_field__closure.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:104:11 Stflow_setter_arg_field__closure.s');
    return _s;
  }
}

void flow_setter_arg_field__closure() {
  p('fixture.dart:110:6 flow_setter_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:113:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__closure();
    o.s = a;
    final r = o.s;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Stflow_setter_arg_field__iface {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:128:7 Stflow_setter_arg_field__iface.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:132:11 Stflow_setter_arg_field__iface.s');
    return _s;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:143:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__iface();
    o.s = a;
    final r = o.s;
    return r;
  }
}

void flow_setter_arg_field__iface() {
  p('fixture.dart:154:6 flow_setter_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Stflow_setter_arg_field__field {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:164:7 Stflow_setter_arg_field__field.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:168:11 Stflow_setter_arg_field__field.s');
    return _s;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:177:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__field();
    o.s = a;
    final r = o.s;
    this.f = r;
  }
}

void flow_setter_arg_field__field() {
  p('fixture.dart:188:6 flow_setter_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Stflow_setter_arg_field__elem {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:199:7 Stflow_setter_arg_field__elem.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:203:11 Stflow_setter_arg_field__elem.s');
    return _s;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:209:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__elem();
  o.s = a;
  final r = o.s;
  return <int>[r];
}

void flow_setter_arg_field__elem() {
  p('fixture.dart:219:6 flow_setter_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Stctrl_1__call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:229:7 Stctrl_1__call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:233:11 Stctrl_1__call.s');
    return _s;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:239:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__call();
  o.s = a;
  final r = o.s;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:249:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Stctrl_1__generic {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:258:7 Stctrl_1__generic.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:262:11 Stctrl_1__generic.s');
    return _s;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:268:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:275:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__generic();
  o.s = a;
  final r = o.s;
  return r;
}

class Stctrl_1__file {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:288:7 Stctrl_1__file.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:292:11 Stctrl_1__file.s');
    return _s;
  }
}

void ctrl_1__file() {
  p('fixture.dart:298:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:305:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Stctrl_1__closure {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:314:7 Stctrl_1__closure.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:318:11 Stctrl_1__closure.s');
    return _s;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:324:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:327:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__closure();
    o.s = a;
    final r = o.s;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Stctrl_1__iface {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:342:7 Stctrl_1__iface.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:346:11 Stctrl_1__iface.s');
    return _s;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:357:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__iface();
    o.s = a;
    final r = o.s;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:368:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Stctrl_1__field {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:378:7 Stctrl_1__field.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:382:11 Stctrl_1__field.s');
    return _s;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:391:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__field();
    o.s = a;
    final r = o.s;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:402:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Stctrl_1__elem {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:413:7 Stctrl_1__elem.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:417:11 Stctrl_1__elem.s');
    return _s;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:423:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__elem();
  o.s = a;
  final r = o.s;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:433:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Stflow_setter_arg_field__mixin {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:443:7 Stflow_setter_arg_field__mixin.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:447:11 Stflow_setter_arg_field__mixin.s');
    return _s;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:454:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__mixin();
    o.s = a;
    final r = o.s;
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_setter_arg_field__mixin() {
  p('fixture.dart:467:6 flow_setter_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Stctrl_1__mixin {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:477:7 Stctrl_1__mixin.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:481:11 Stctrl_1__mixin.s');
    return _s;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:488:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__mixin();
    o.s = a;
    final r = o.s;
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:501:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg_field__call': flow_setter_arg_field__call, 'flow_setter_arg_field__generic': flow_setter_arg_field__generic, 'flow_setter_arg_field__file': flow_setter_arg_field__file, 'flow_setter_arg_field__pkg': flow_setter_arg_field__pkg, 'flow_setter_arg_field__closure': flow_setter_arg_field__closure, 'flow_setter_arg_field__iface': flow_setter_arg_field__iface, 'flow_setter_arg_field__field': flow_setter_arg_field__field, 'flow_setter_arg_field__elem': flow_setter_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_setter_arg_field__mixin': flow_setter_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
