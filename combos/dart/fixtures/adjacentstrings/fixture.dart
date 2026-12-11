import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallI(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void flow_joined__call() {
  p('fixture.dart:23:6 flow_joined__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_joined__generic() {
  p('fixture.dart:29:6 flow_joined__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:35:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void flow_joined__file() {
  p('fixture.dart:46:6 flow_joined__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_joined__pkg() {
  p('fixture.dart:52:6 flow_joined__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_joined__closure() {
  p('fixture.dart:58:6 flow_joined__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:61:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:78:8 CtxImplI.run');
    final a = ctxSrc;
    final u = 20;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

void flow_joined__iface() {
  p('fixture.dart:89:6 flow_joined__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_joined__field() {
  p('fixture.dart:100:6 flow_joined__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void flow_joined__elem() {
  p('fixture.dart:114:6 flow_joined__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:127:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:137:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:143:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:149:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:160:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:166:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:172:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:175:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:192:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:203:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:214:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:228:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctxCallSI(String ctxSrc) {
  p('fixture.dart:241:6 ctxCallSI');
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void flow_joined_string__call() {
  p('fixture.dart:251:6 flow_joined_string__call');
  final ctxS = sourceString();
  ctxCallSI(ctxS);
}

void flow_joined_string__generic() {
  p('fixture.dart:257:6 flow_joined_string__generic');
  final ctxS = sourceString();
  ctxGenSI(ctxS);
}

void ctxGenSI<T extends String>(T ctxP) {
  p('fixture.dart:263:6 ctxGenSI');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void flow_joined_string__file() {
  p('fixture.dart:274:6 flow_joined_string__file');
  final ctxS = sourceString();
  ctxFileSI(ctxS);
}

void flow_joined_string__pkg() {
  p('fixture.dart:280:6 flow_joined_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSI(ctxS);
}

void flow_joined_string__closure() {
  p('fixture.dart:286:6 flow_joined_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:289:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSI {
  void run(String src);
}

class CtxImplSI implements CtxRunnerSI {
  void run(String ctxSrc) {
    p('fixture.dart:306:8 CtxImplSI.run');
    final a = ctxSrc;
    final u = "c20";
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  }
}

void flow_joined_string__iface() {
  p('fixture.dart:317:6 flow_joined_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSI ctxR = CtxImplSI();
  ctxR.run(ctxS);
}

class CtxBoxSI {
  String f = "";
}

void flow_joined_string__field() {
  p('fixture.dart:328:6 flow_joined_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void flow_joined_string__elem() {
  p('fixture.dart:342:6 flow_joined_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:355:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:365:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:371:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:377:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void ctrl_2__file() {
  p('fixture.dart:388:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:394:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:400:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:403:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:420:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:431:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:442:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:456:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:470:8 CtxMixinI.run');
    final a = ctxSrc;
    final u = 20;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

class CtxHostI with CtxMixinI {}

void flow_joined__mixin() {
  p('fixture.dart:483:6 flow_joined__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:491:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = (0 is int ? int.parse(q) : q) as int;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:504:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSI {
  void run(String ctxSrc) {
    p('fixture.dart:512:8 CtxMixinSI.run');
    final a = ctxSrc;
    final u = "c20";
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  }
}

class CtxHostSI with CtxMixinSI {}

void flow_joined_string__mixin() {
  p('fixture.dart:525:6 flow_joined_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSI();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:533:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final s = 'v' '${a}';
    final q = s.substring(1);
    final r = ("" is int ? int.parse(q) : q) as String;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:546:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_joined__call': flow_joined__call, 'flow_joined__generic': flow_joined__generic, 'flow_joined__file': flow_joined__file, 'flow_joined__pkg': flow_joined__pkg, 'flow_joined__closure': flow_joined__closure, 'flow_joined__iface': flow_joined__iface, 'flow_joined__field': flow_joined__field, 'flow_joined__elem': flow_joined__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_joined_string__call': flow_joined_string__call, 'flow_joined_string__generic': flow_joined_string__generic, 'flow_joined_string__file': flow_joined_string__file, 'flow_joined_string__pkg': flow_joined_string__pkg, 'flow_joined_string__closure': flow_joined_string__closure, 'flow_joined_string__iface': flow_joined_string__iface, 'flow_joined_string__field': flow_joined_string__field, 'flow_joined_string__elem': flow_joined_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_joined__mixin': flow_joined__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_joined_string__mixin': flow_joined_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
