import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_prefixed_field__call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:17:11 Fxflow_prefixed_field__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:21:7 Fxflow_prefixed_field__call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:25:18 Fxflow_prefixed_field__call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:29:14 Fxflow_prefixed_field__call.s');
    _s = x;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:35:5 ctxCallE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__call();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__call.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__call.s;
  return x + y + z;
}

void flow_prefixed_field__call() {
  p('fixture.dart:51:6 flow_prefixed_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_prefixed_field__generic {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:62:11 Fxflow_prefixed_field__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:66:7 Fxflow_prefixed_field__generic.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:70:18 Fxflow_prefixed_field__generic.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:74:14 Fxflow_prefixed_field__generic.s');
    _s = x;
  }
}

void flow_prefixed_field__generic() {
  p('fixture.dart:80:6 flow_prefixed_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:87:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__generic();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__generic.s;
  return x + y + z;
}

class Fxflow_prefixed_field__file {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:108:11 Fxflow_prefixed_field__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:112:7 Fxflow_prefixed_field__file.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:116:18 Fxflow_prefixed_field__file.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:120:14 Fxflow_prefixed_field__file.s');
    _s = x;
  }
}

void flow_prefixed_field__file() {
  p('fixture.dart:126:6 flow_prefixed_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_prefixed_field__pkg() {
  p('fixture.dart:133:6 flow_prefixed_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Fxflow_prefixed_field__closure {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:144:11 Fxflow_prefixed_field__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:148:7 Fxflow_prefixed_field__closure.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:152:18 Fxflow_prefixed_field__closure.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:156:14 Fxflow_prefixed_field__closure.s');
    _s = x;
  }
}

void flow_prefixed_field__closure() {
  p('fixture.dart:162:6 flow_prefixed_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:165:17 func-lit');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__closure();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__closure.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__closure.s;
    return x + y + z;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_prefixed_field__iface {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:188:11 Fxflow_prefixed_field__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:192:7 Fxflow_prefixed_field__iface.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:196:18 Fxflow_prefixed_field__iface.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:200:14 Fxflow_prefixed_field__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:211:7 CtxImplE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__iface();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__iface.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__iface.s;
    return x + y + z;
  }
}

void flow_prefixed_field__iface() {
  p('fixture.dart:228:6 flow_prefixed_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_prefixed_field__field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:240:11 Fxflow_prefixed_field__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:244:7 Fxflow_prefixed_field__field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:248:18 Fxflow_prefixed_field__field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:252:14 Fxflow_prefixed_field__field.s');
    _s = x;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:261:8 CtxBoxE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__field();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__field.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__field.s;
    this.f = x + y + z;
  }
}

void flow_prefixed_field__field() {
  p('fixture.dart:278:6 flow_prefixed_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_prefixed_field__elem {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:291:11 Fxflow_prefixed_field__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:295:7 Fxflow_prefixed_field__elem.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:299:18 Fxflow_prefixed_field__elem.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:303:14 Fxflow_prefixed_field__elem.s');
    _s = x;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:309:11 ctxElemE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__elem();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__elem.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__elem.s;
  return <int>[x + y + z];
}

void flow_prefixed_field__elem() {
  p('fixture.dart:325:6 flow_prefixed_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxctrl_1__call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:337:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:341:7 Fxctrl_1__call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:345:18 Fxctrl_1__call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:349:14 Fxctrl_1__call.s');
    _s = x;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:355:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__call();
  o.f = a;
  o.v = b;
  Fxctrl_1__call.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__call.s;
  return x + y + z;
}

void ctrl_1__call() {
  p('fixture.dart:371:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__generic {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:382:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:386:7 Fxctrl_1__generic.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:390:18 Fxctrl_1__generic.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:394:14 Fxctrl_1__generic.s');
    _s = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:400:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:407:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__generic();
  o.f = a;
  o.v = b;
  Fxctrl_1__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__generic.s;
  return x + y + z;
}

class Fxctrl_1__file {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:428:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:432:7 Fxctrl_1__file.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:436:18 Fxctrl_1__file.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:440:14 Fxctrl_1__file.s');
    _s = x;
  }
}

void ctrl_1__file() {
  p('fixture.dart:446:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:453:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__closure {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:464:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:468:7 Fxctrl_1__closure.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:472:18 Fxctrl_1__closure.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:476:14 Fxctrl_1__closure.s');
    _s = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:482:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:485:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__closure();
    o.f = a;
    o.v = b;
    Fxctrl_1__closure.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__closure.s;
    return x + y + z;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__iface {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:508:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:512:7 Fxctrl_1__iface.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:516:18 Fxctrl_1__iface.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:520:14 Fxctrl_1__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:531:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__iface();
    o.f = a;
    o.v = b;
    Fxctrl_1__iface.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__iface.s;
    return x + y + z;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:548:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:560:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:564:7 Fxctrl_1__field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:568:18 Fxctrl_1__field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:572:14 Fxctrl_1__field.s');
    _s = x;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:581:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__field();
    o.f = a;
    o.v = b;
    Fxctrl_1__field.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__field.s;
    this.f = x + y + z;
  }
}

void ctrl_1__field() {
  p('fixture.dart:598:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxctrl_1__elem {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:611:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:615:7 Fxctrl_1__elem.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:619:18 Fxctrl_1__elem.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:623:14 Fxctrl_1__elem.s');
    _s = x;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:629:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__elem();
  o.f = a;
  o.v = b;
  Fxctrl_1__elem.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__elem.s;
  return <int>[x + y + z];
}

void ctrl_1__elem() {
  p('fixture.dart:645:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_prefixed_field__mixin {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:657:11 Fxflow_prefixed_field__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:661:7 Fxflow_prefixed_field__mixin.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:665:18 Fxflow_prefixed_field__mixin.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:669:14 Fxflow_prefixed_field__mixin.s');
    _s = x;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:676:7 CtxMixinE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__mixin();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__mixin.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__mixin.s;
    return x + y + z;
  }
}

class CtxHostE with CtxMixinE {}

void flow_prefixed_field__mixin() {
  p('fixture.dart:695:6 flow_prefixed_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__mixin {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:707:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:711:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:715:18 Fxctrl_1__mixin.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:719:14 Fxctrl_1__mixin.s');
    _s = x;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:726:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__mixin();
    o.f = a;
    o.v = b;
    Fxctrl_1__mixin.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__mixin.s;
    return x + y + z;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:745:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__call': flow_prefixed_field__call, 'flow_prefixed_field__generic': flow_prefixed_field__generic, 'flow_prefixed_field__file': flow_prefixed_field__file, 'flow_prefixed_field__pkg': flow_prefixed_field__pkg, 'flow_prefixed_field__closure': flow_prefixed_field__closure, 'flow_prefixed_field__iface': flow_prefixed_field__iface, 'flow_prefixed_field__field': flow_prefixed_field__field, 'flow_prefixed_field__elem': flow_prefixed_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_prefixed_field__mixin': flow_prefixed_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
