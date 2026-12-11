import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept__call {
  int? _n;
  int? get n {
    p('fixture.dart:15:12 Fnflow_kept__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:19:7 Fnflow_kept__call.n');
    _n = x;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:25:5 ctxCallE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

void flow_kept__call() {
  p('fixture.dart:38:6 flow_kept__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fnflow_kept__generic {
  int? _n;
  int? get n {
    p('fixture.dart:47:12 Fnflow_kept__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:51:7 Fnflow_kept__generic.n');
    _n = x;
  }
}

void flow_kept__generic() {
  p('fixture.dart:57:6 flow_kept__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:64:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

class Fnflow_kept__file {
  int? _n;
  int? get n {
    p('fixture.dart:80:12 Fnflow_kept__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:84:7 Fnflow_kept__file.n');
    _n = x;
  }
}

void flow_kept__file() {
  p('fixture.dart:90:6 flow_kept__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_kept__pkg() {
  p('fixture.dart:97:6 flow_kept__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Fnflow_kept__closure {
  int? _n;
  int? get n {
    p('fixture.dart:106:12 Fnflow_kept__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:110:7 Fnflow_kept__closure.n');
    _n = x;
  }
}

void flow_kept__closure() {
  p('fixture.dart:116:6 flow_kept__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:119:17 func-lit');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fnflow_kept__iface {
  int? _n;
  int? get n {
    p('fixture.dart:137:12 Fnflow_kept__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:141:7 Fnflow_kept__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:152:7 CtxImplE.run');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

void flow_kept__iface() {
  p('fixture.dart:166:6 flow_kept__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fnflow_kept__field {
  int? _n;
  int? get n {
    p('fixture.dart:176:12 Fnflow_kept__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:180:7 Fnflow_kept__field.n');
    _n = x;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:189:8 CtxBoxE.run');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__field();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    this.f = o.n ?? 0;
  }
}

void flow_kept__field() {
  p('fixture.dart:203:6 flow_kept__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fnflow_kept__elem {
  int? _n;
  int? get n {
    p('fixture.dart:214:12 Fnflow_kept__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:218:7 Fnflow_kept__elem.n');
    _n = x;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:224:11 ctxElemE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return <int>[o.n ?? 0];
}

void flow_kept__elem() {
  p('fixture.dart:237:6 flow_kept__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fnflow_cond__call {
  int? _n;
  int? get n {
    p('fixture.dart:247:12 Fnflow_cond__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:251:7 Fnflow_cond__call.n');
    _n = x;
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:257:5 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

void flow_cond__call() {
  p('fixture.dart:270:6 flow_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Fnflow_cond__generic {
  int? _n;
  int? get n {
    p('fixture.dart:279:12 Fnflow_cond__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:283:7 Fnflow_cond__generic.n');
    _n = x;
  }
}

void flow_cond__generic() {
  p('fixture.dart:289:6 flow_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:296:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

class Fnflow_cond__file {
  int? _n;
  int? get n {
    p('fixture.dart:312:12 Fnflow_cond__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:316:7 Fnflow_cond__file.n');
    _n = x;
  }
}

void flow_cond__file() {
  p('fixture.dart:322:6 flow_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_cond__pkg() {
  p('fixture.dart:329:6 flow_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

class Fnflow_cond__closure {
  int? _n;
  int? get n {
    p('fixture.dart:338:12 Fnflow_cond__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:342:7 Fnflow_cond__closure.n');
    _n = x;
  }
}

void flow_cond__closure() {
  p('fixture.dart:348:6 flow_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:351:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fnflow_cond__iface {
  int? _n;
  int? get n {
    p('fixture.dart:369:12 Fnflow_cond__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:373:7 Fnflow_cond__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:384:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

void flow_cond__iface() {
  p('fixture.dart:398:6 flow_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fnflow_cond__field {
  int? _n;
  int? get n {
    p('fixture.dart:408:12 Fnflow_cond__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:412:7 Fnflow_cond__field.n');
    _n = x;
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:421:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__field();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    this.f = o.n ?? 0;
  }
}

void flow_cond__field() {
  p('fixture.dart:435:6 flow_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fnflow_cond__elem {
  int? _n;
  int? get n {
    p('fixture.dart:446:12 Fnflow_cond__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:450:7 Fnflow_cond__elem.n');
    _n = x;
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:456:11 ctxElemI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return <int>[o.n ?? 0];
}

void flow_cond__elem() {
  p('fixture.dart:469:6 flow_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fnctrl_1__call {
  int? _n;
  int? get n {
    p('fixture.dart:479:12 Fnctrl_1__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:483:7 Fnctrl_1__call.n');
    _n = x;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:489:5 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

void ctrl_1__call() {
  p('fixture.dart:502:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Fnctrl_1__generic {
  int? _n;
  int? get n {
    p('fixture.dart:511:12 Fnctrl_1__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:515:7 Fnctrl_1__generic.n');
    _n = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:521:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:528:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

class Fnctrl_1__file {
  int? _n;
  int? get n {
    p('fixture.dart:544:12 Fnctrl_1__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:548:7 Fnctrl_1__file.n');
    _n = x;
  }
}

void ctrl_1__file() {
  p('fixture.dart:554:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:561:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Fnctrl_1__closure {
  int? _n;
  int? get n {
    p('fixture.dart:570:12 Fnctrl_1__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:574:7 Fnctrl_1__closure.n');
    _n = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:580:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:583:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fnctrl_1__iface {
  int? _n;
  int? get n {
    p('fixture.dart:601:12 Fnctrl_1__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:605:7 Fnctrl_1__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:616:7 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:630:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fnctrl_1__field {
  int? _n;
  int? get n {
    p('fixture.dart:640:12 Fnctrl_1__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:644:7 Fnctrl_1__field.n');
    _n = x;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:653:8 CtxBoxC.run');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__field();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    this.f = o.n ?? 0;
  }
}

void ctrl_1__field() {
  p('fixture.dart:667:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fnctrl_1__elem {
  int? _n;
  int? get n {
    p('fixture.dart:678:12 Fnctrl_1__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:682:7 Fnctrl_1__elem.n');
    _n = x;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:688:11 ctxElemC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return <int>[o.n ?? 0];
}

void ctrl_1__elem() {
  p('fixture.dart:701:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fnflow_kept__mixin {
  int? _n;
  int? get n {
    p('fixture.dart:711:12 Fnflow_kept__mixin.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:715:7 Fnflow_kept__mixin.n');
    _n = x;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:722:7 CtxMixinE.run');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__mixin();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

class CtxHostE with CtxMixinE {}

void flow_kept__mixin() {
  p('fixture.dart:738:6 flow_kept__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fnflow_cond__mixin {
  int? _n;
  int? get n {
    p('fixture.dart:748:12 Fnflow_cond__mixin.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:752:7 Fnflow_cond__mixin.n');
    _n = x;
  }
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:759:7 CtxMixinI.run');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__mixin();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

class CtxHostI with CtxMixinI {}

void flow_cond__mixin() {
  p('fixture.dart:775:6 flow_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Fnctrl_1__mixin {
  int? _n;
  int? get n {
    p('fixture.dart:785:12 Fnctrl_1__mixin.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:789:7 Fnctrl_1__mixin.n');
    _n = x;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:796:7 CtxMixinC.run');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__mixin();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:812:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept__call': flow_kept__call, 'flow_kept__generic': flow_kept__generic, 'flow_kept__file': flow_kept__file, 'flow_kept__pkg': flow_kept__pkg, 'flow_kept__closure': flow_kept__closure, 'flow_kept__iface': flow_kept__iface, 'flow_kept__field': flow_kept__field, 'flow_kept__elem': flow_kept__elem, 'flow_cond__call': flow_cond__call, 'flow_cond__generic': flow_cond__generic, 'flow_cond__file': flow_cond__file, 'flow_cond__pkg': flow_cond__pkg, 'flow_cond__closure': flow_cond__closure, 'flow_cond__iface': flow_cond__iface, 'flow_cond__field': flow_cond__field, 'flow_cond__elem': flow_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_kept__mixin': flow_kept__mixin, 'flow_cond__mixin': flow_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
