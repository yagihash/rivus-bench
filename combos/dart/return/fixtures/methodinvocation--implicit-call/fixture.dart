import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_implicit_call_arg_result__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_implicit_call_arg_result__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_implicit_call_arg_result__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_implicit_call_arg_result__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_implicit_call_arg_result__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_implicit_call_arg_result__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_implicit_call_arg_result__call.call');
    return a;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:44:5 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__call();
  final r = o(a);
  return r;
}

void flow_implicit_call_arg_result__call() {
  p('fixture.dart:53:6 flow_implicit_call_arg_result__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__generic? next;
  int get v {
    p('fixture.dart:65:11 Fxflow_implicit_call_arg_result__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:69:7 Fxflow_implicit_call_arg_result__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:73:8 Fxflow_implicit_call_arg_result__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:77:7 Fxflow_implicit_call_arg_result__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:81:7 Fxflow_implicit_call_arg_result__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:85:7 Fxflow_implicit_call_arg_result__generic.call');
    return a;
  }
}

void flow_implicit_call_arg_result__generic() {
  p('fixture.dart:91:6 flow_implicit_call_arg_result__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:98:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__generic();
  final r = o(a);
  return r;
}

class Fxflow_implicit_call_arg_result__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__file? next;
  int get v {
    p('fixture.dart:113:11 Fxflow_implicit_call_arg_result__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:117:7 Fxflow_implicit_call_arg_result__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:121:8 Fxflow_implicit_call_arg_result__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:125:7 Fxflow_implicit_call_arg_result__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:129:7 Fxflow_implicit_call_arg_result__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:133:7 Fxflow_implicit_call_arg_result__file.call');
    return a;
  }
}

void flow_implicit_call_arg_result__file() {
  p('fixture.dart:139:6 flow_implicit_call_arg_result__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_implicit_call_arg_result__pkg() {
  p('fixture.dart:146:6 flow_implicit_call_arg_result__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__closure? next;
  int get v {
    p('fixture.dart:158:11 Fxflow_implicit_call_arg_result__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:162:7 Fxflow_implicit_call_arg_result__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:166:8 Fxflow_implicit_call_arg_result__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:170:7 Fxflow_implicit_call_arg_result__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:174:7 Fxflow_implicit_call_arg_result__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:178:7 Fxflow_implicit_call_arg_result__closure.call');
    return a;
  }
}

void flow_implicit_call_arg_result__closure() {
  p('fixture.dart:184:6 flow_implicit_call_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:187:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__closure();
    final r = o(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__iface? next;
  int get v {
    p('fixture.dart:204:11 Fxflow_implicit_call_arg_result__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:208:7 Fxflow_implicit_call_arg_result__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:212:8 Fxflow_implicit_call_arg_result__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:216:7 Fxflow_implicit_call_arg_result__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:220:7 Fxflow_implicit_call_arg_result__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:224:7 Fxflow_implicit_call_arg_result__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:235:7 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__iface();
    final r = o(a);
    return r;
  }
}

void flow_implicit_call_arg_result__iface() {
  p('fixture.dart:245:6 flow_implicit_call_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_implicit_call_arg_result__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__field? next;
  int get v {
    p('fixture.dart:258:11 Fxflow_implicit_call_arg_result__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:262:7 Fxflow_implicit_call_arg_result__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:266:8 Fxflow_implicit_call_arg_result__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:270:7 Fxflow_implicit_call_arg_result__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:274:7 Fxflow_implicit_call_arg_result__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:278:7 Fxflow_implicit_call_arg_result__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:287:8 CtxBoxE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__field();
    final r = o(a);
    this.f = r;
  }
}

void flow_implicit_call_arg_result__field() {
  p('fixture.dart:297:6 flow_implicit_call_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__elem? next;
  int get v {
    p('fixture.dart:311:11 Fxflow_implicit_call_arg_result__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:315:7 Fxflow_implicit_call_arg_result__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:319:8 Fxflow_implicit_call_arg_result__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:323:7 Fxflow_implicit_call_arg_result__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:327:7 Fxflow_implicit_call_arg_result__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:331:7 Fxflow_implicit_call_arg_result__elem.call');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:337:11 ctxElemE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__elem();
  final r = o(a);
  return <int>[r];
}

void flow_implicit_call_arg_result__elem() {
  p('fixture.dart:346:6 flow_implicit_call_arg_result__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:359:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:363:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:367:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:371:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:375:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:379:7 Fxctrl_1__call.call');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:385:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final r = o(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:394:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:406:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:410:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:414:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:418:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:422:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:426:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:432:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:439:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final r = o(a);
  return r;
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:454:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:458:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:462:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:466:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:470:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:474:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:480:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:487:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:499:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:503:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:507:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:511:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:515:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:519:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:525:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:528:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__closure();
    final r = o(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface? next;
  int get v {
    p('fixture.dart:545:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:549:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:553:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:557:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:561:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:565:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:576:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final r = o(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:586:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field? next;
  int get v {
    p('fixture.dart:599:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:603:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:607:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:611:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:615:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:619:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:628:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__field();
    final r = o(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:638:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:652:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:656:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:660:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:664:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:668:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:672:7 Fxctrl_1__elem.call');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:678:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final r = o(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:687:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_implicit_call_arg_result__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__mixin? next;
  int get v {
    p('fixture.dart:700:11 Fxflow_implicit_call_arg_result__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:704:7 Fxflow_implicit_call_arg_result__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:708:8 Fxflow_implicit_call_arg_result__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:712:7 Fxflow_implicit_call_arg_result__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:716:7 Fxflow_implicit_call_arg_result__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:720:7 Fxflow_implicit_call_arg_result__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:727:7 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__mixin();
    final r = o(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_implicit_call_arg_result__mixin() {
  p('fixture.dart:739:6 flow_implicit_call_arg_result__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__mixin? next;
  int get v {
    p('fixture.dart:752:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:756:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:760:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:764:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:768:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:772:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:779:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__mixin();
    final r = o(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:791:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__call': flow_implicit_call_arg_result__call, 'flow_implicit_call_arg_result__generic': flow_implicit_call_arg_result__generic, 'flow_implicit_call_arg_result__file': flow_implicit_call_arg_result__file, 'flow_implicit_call_arg_result__pkg': flow_implicit_call_arg_result__pkg, 'flow_implicit_call_arg_result__closure': flow_implicit_call_arg_result__closure, 'flow_implicit_call_arg_result__iface': flow_implicit_call_arg_result__iface, 'flow_implicit_call_arg_result__field': flow_implicit_call_arg_result__field, 'flow_implicit_call_arg_result__elem': flow_implicit_call_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_implicit_call_arg_result__mixin': flow_implicit_call_arg_result__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
