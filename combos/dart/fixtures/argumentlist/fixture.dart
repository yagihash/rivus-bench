import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int sum2flow_first__call(int a, int b) {
  p('fixture.dart:13:5 sum2flow_first__call');
  return a + b;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__call(a, b);
  sink(r);
}

void flow_first__call() {
  p('fixture.dart:27:6 flow_first__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int sum2flow_first__generic(int a, int b) {
  p('fixture.dart:33:5 sum2flow_first__generic');
  return a + b;
}

void flow_first__generic() {
  p('fixture.dart:38:6 flow_first__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__generic(a, b);
  sink(r);
}

int sum2flow_first__file(int a, int b) {
  p('fixture.dart:54:5 sum2flow_first__file');
  return a + b;
}

void flow_first__file() {
  p('fixture.dart:59:6 flow_first__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_first__pkg() {
  p('fixture.dart:65:6 flow_first__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int sum2flow_first__closure(int a, int b) {
  p('fixture.dart:71:5 sum2flow_first__closure');
  return a + b;
}

void flow_first__closure() {
  p('fixture.dart:76:6 flow_first__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:79:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__closure(a, b);
    sink(r);
  };
  ctxCl();
}

int sum2flow_first__iface(int a, int b) {
  p('fixture.dart:90:5 sum2flow_first__iface');
  return a + b;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:100:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__iface(a, b);
    sink(r);
  }
}

void flow_first__iface() {
  p('fixture.dart:110:6 flow_first__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int sum2flow_first__field(int a, int b) {
  p('fixture.dart:117:5 sum2flow_first__field');
  return a + b;
}

class CtxBoxE {
  int f = 0;
}

void flow_first__field() {
  p('fixture.dart:126:6 flow_first__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__field(a, b);
  sink(r);
}

int sum2flow_first__elem(int a, int b) {
  p('fixture.dart:139:5 sum2flow_first__elem');
  return a + b;
}

void flow_first__elem() {
  p('fixture.dart:144:6 flow_first__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__elem(a, b);
  sink(r);
}

int sum2ctrl_1__call(int a, int b) {
  p('fixture.dart:156:5 sum2ctrl_1__call');
  return a + b;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:161:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__call(a, b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:170:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int sum2ctrl_1__generic(int a, int b) {
  p('fixture.dart:176:5 sum2ctrl_1__generic');
  return a + b;
}

void ctrl_1__generic() {
  p('fixture.dart:181:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:187:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__generic(a, b);
  sink(r);
}

int sum2ctrl_1__file(int a, int b) {
  p('fixture.dart:197:5 sum2ctrl_1__file');
  return a + b;
}

void ctrl_1__file() {
  p('fixture.dart:202:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:208:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int sum2ctrl_1__closure(int a, int b) {
  p('fixture.dart:214:5 sum2ctrl_1__closure');
  return a + b;
}

void ctrl_1__closure() {
  p('fixture.dart:219:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:222:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__closure(a, b);
    sink(r);
  };
  ctxCl();
}

int sum2ctrl_1__iface(int a, int b) {
  p('fixture.dart:233:5 sum2ctrl_1__iface');
  return a + b;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:243:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__iface(a, b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int sum2ctrl_1__field(int a, int b) {
  p('fixture.dart:260:5 sum2ctrl_1__field');
  return a + b;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:269:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__field(a, b);
  sink(r);
}

int sum2ctrl_1__elem(int a, int b) {
  p('fixture.dart:282:5 sum2ctrl_1__elem');
  return a + b;
}

void ctrl_1__elem() {
  p('fixture.dart:287:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__elem(a, b);
  sink(r);
}

String sum2flow_first_string__call(String a, String b) {
  p('fixture.dart:299:8 sum2flow_first_string__call');
  return a + b;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:304:6 ctxCallSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__call(a, b);
  sinkString(r);
}

void flow_first_string__call() {
  p('fixture.dart:313:6 flow_first_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String sum2flow_first_string__generic(String a, String b) {
  p('fixture.dart:319:8 sum2flow_first_string__generic');
  return a + b;
}

void flow_first_string__generic() {
  p('fixture.dart:324:6 flow_first_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:330:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__generic(a, b);
  sinkString(r);
}

String sum2flow_first_string__file(String a, String b) {
  p('fixture.dart:340:8 sum2flow_first_string__file');
  return a + b;
}

void flow_first_string__file() {
  p('fixture.dart:345:6 flow_first_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_first_string__pkg() {
  p('fixture.dart:351:6 flow_first_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String sum2flow_first_string__closure(String a, String b) {
  p('fixture.dart:357:8 sum2flow_first_string__closure');
  return a + b;
}

void flow_first_string__closure() {
  p('fixture.dart:362:6 flow_first_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:365:17 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final r = sum2flow_first_string__closure(a, b);
    sinkString(r);
  };
  ctxCl();
}

String sum2flow_first_string__iface(String a, String b) {
  p('fixture.dart:376:8 sum2flow_first_string__iface');
  return a + b;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:386:8 CtxImplSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final r = sum2flow_first_string__iface(a, b);
    sinkString(r);
  }
}

void flow_first_string__iface() {
  p('fixture.dart:396:6 flow_first_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String sum2flow_first_string__field(String a, String b) {
  p('fixture.dart:403:8 sum2flow_first_string__field');
  return a + b;
}

class CtxBoxSE {
  String f = "";
}

void flow_first_string__field() {
  p('fixture.dart:412:6 flow_first_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__field(a, b);
  sinkString(r);
}

String sum2flow_first_string__elem(String a, String b) {
  p('fixture.dart:425:8 sum2flow_first_string__elem');
  return a + b;
}

void flow_first_string__elem() {
  p('fixture.dart:430:6 flow_first_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__elem(a, b);
  sinkString(r);
}

String sum2ctrl_2__call(String a, String b) {
  p('fixture.dart:442:8 sum2ctrl_2__call');
  return a + b;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:447:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__call(a, b);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:456:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String sum2ctrl_2__generic(String a, String b) {
  p('fixture.dart:462:8 sum2ctrl_2__generic');
  return a + b;
}

void ctrl_2__generic() {
  p('fixture.dart:467:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:473:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__generic(a, b);
  sinkString(r);
}

String sum2ctrl_2__file(String a, String b) {
  p('fixture.dart:483:8 sum2ctrl_2__file');
  return a + b;
}

void ctrl_2__file() {
  p('fixture.dart:488:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:494:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String sum2ctrl_2__closure(String a, String b) {
  p('fixture.dart:500:8 sum2ctrl_2__closure');
  return a + b;
}

void ctrl_2__closure() {
  p('fixture.dart:505:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:508:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final r = sum2ctrl_2__closure(a, b);
    sinkString(r);
  };
  ctxCl();
}

String sum2ctrl_2__iface(String a, String b) {
  p('fixture.dart:519:8 sum2ctrl_2__iface');
  return a + b;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:529:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final r = sum2ctrl_2__iface(a, b);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:539:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String sum2ctrl_2__field(String a, String b) {
  p('fixture.dart:546:8 sum2ctrl_2__field');
  return a + b;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:555:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__field(a, b);
  sinkString(r);
}

String sum2ctrl_2__elem(String a, String b) {
  p('fixture.dart:568:8 sum2ctrl_2__elem');
  return a + b;
}

void ctrl_2__elem() {
  p('fixture.dart:573:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__elem(a, b);
  sinkString(r);
}

int sum2flow_first__mixin(int a, int b) {
  p('fixture.dart:585:5 sum2flow_first__mixin');
  return a + b;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:591:8 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final r = sum2flow_first__mixin(a, b);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_first__mixin() {
  p('fixture.dart:603:6 flow_first__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int sum2ctrl_1__mixin(int a, int b) {
  p('fixture.dart:610:5 sum2ctrl_1__mixin');
  return a + b;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:616:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final r = sum2ctrl_1__mixin(a, b);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:628:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String sum2flow_first_string__mixin(String a, String b) {
  p('fixture.dart:635:8 sum2flow_first_string__mixin');
  return a + b;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:641:8 CtxMixinSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final r = sum2flow_first_string__mixin(a, b);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_first_string__mixin() {
  p('fixture.dart:653:6 flow_first_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String sum2ctrl_2__mixin(String a, String b) {
  p('fixture.dart:660:8 sum2ctrl_2__mixin');
  return a + b;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:666:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final r = sum2ctrl_2__mixin(a, b);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:678:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_first__call': flow_first__call, 'flow_first__generic': flow_first__generic, 'flow_first__file': flow_first__file, 'flow_first__pkg': flow_first__pkg, 'flow_first__closure': flow_first__closure, 'flow_first__iface': flow_first__iface, 'flow_first__field': flow_first__field, 'flow_first__elem': flow_first__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_first_string__call': flow_first_string__call, 'flow_first_string__generic': flow_first_string__generic, 'flow_first_string__file': flow_first_string__file, 'flow_first_string__pkg': flow_first_string__pkg, 'flow_first_string__closure': flow_first_string__closure, 'flow_first_string__iface': flow_first_string__iface, 'flow_first_string__field': flow_first_string__field, 'flow_first_string__elem': flow_first_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_first__mixin': flow_first__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_first_string__mixin': flow_first_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
