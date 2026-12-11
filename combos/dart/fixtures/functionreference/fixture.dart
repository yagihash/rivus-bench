import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

T sameg<T>(T v) {
  p('fixture.dart:13:3 sameg');
  return v;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void flow_ref_call__call() {
  p('fixture.dart:27:6 flow_ref_call__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_ref_call__generic() {
  p('fixture.dart:33:6 flow_ref_call__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:39:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void flow_ref_call__file() {
  p('fixture.dart:49:6 flow_ref_call__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_ref_call__pkg() {
  p('fixture.dart:55:6 flow_ref_call__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_ref_call__closure() {
  p('fixture.dart:61:6 flow_ref_call__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:64:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:80:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  }
}

void flow_ref_call__iface() {
  p('fixture.dart:90:6 flow_ref_call__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_ref_call__field() {
  p('fixture.dart:101:6 flow_ref_call__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void flow_ref_call__elem() {
  p('fixture.dart:114:6 flow_ref_call__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:126:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:135:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:141:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:147:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:157:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:163:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:169:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:172:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:188:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:198:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:209:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:222:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:234:6 ctxCallSE');
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void flow_ref_call_string__call() {
  p('fixture.dart:243:6 flow_ref_call_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_ref_call_string__generic() {
  p('fixture.dart:249:6 flow_ref_call_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:255:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void flow_ref_call_string__file() {
  p('fixture.dart:265:6 flow_ref_call_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_ref_call_string__pkg() {
  p('fixture.dart:271:6 flow_ref_call_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_ref_call_string__closure() {
  p('fixture.dart:277:6 flow_ref_call_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:280:17 func-lit');
    final u = "c20";
    final a = ctxSrc;
    final f = sameg<String>;
    final r = f(a);
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:296:8 CtxImplSE.run');
    final u = "c20";
    final a = ctxSrc;
    final f = sameg<String>;
    final r = f(a);
    sinkString(r);
  }
}

void flow_ref_call_string__iface() {
  p('fixture.dart:306:6 flow_ref_call_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_ref_call_string__field() {
  p('fixture.dart:317:6 flow_ref_call_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void flow_ref_call_string__elem() {
  p('fixture.dart:330:6 flow_ref_call_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c20";
  final a = ctxSrc;
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:342:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:351:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:357:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:363:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void ctrl_2__file() {
  p('fixture.dart:373:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:379:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:385:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:388:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final f = sameg<String>;
    final r = f(a);
    sinkString(r);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:404:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final f = sameg<String>;
    final r = f(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:414:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:425:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void ctrl_2__elem() {
  p('fixture.dart:438:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:451:8 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_ref_call__mixin() {
  p('fixture.dart:463:6 flow_ref_call__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:471:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final f = sameg<int>;
    final r = f(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:483:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:491:8 CtxMixinSE.run');
    final u = "c20";
    final a = ctxSrc;
    final f = sameg<String>;
    final r = f(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_ref_call_string__mixin() {
  p('fixture.dart:503:6 flow_ref_call_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:511:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final f = sameg<String>;
    final r = f(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:523:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ref_call__call': flow_ref_call__call, 'flow_ref_call__generic': flow_ref_call__generic, 'flow_ref_call__file': flow_ref_call__file, 'flow_ref_call__pkg': flow_ref_call__pkg, 'flow_ref_call__closure': flow_ref_call__closure, 'flow_ref_call__iface': flow_ref_call__iface, 'flow_ref_call__field': flow_ref_call__field, 'flow_ref_call__elem': flow_ref_call__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_ref_call_string__call': flow_ref_call_string__call, 'flow_ref_call_string__generic': flow_ref_call_string__generic, 'flow_ref_call_string__file': flow_ref_call_string__file, 'flow_ref_call_string__pkg': flow_ref_call_string__pkg, 'flow_ref_call_string__closure': flow_ref_call_string__closure, 'flow_ref_call_string__iface': flow_ref_call_string__iface, 'flow_ref_call_string__field': flow_ref_call_string__field, 'flow_ref_call_string__elem': flow_ref_call_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_ref_call__mixin': flow_ref_call__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_ref_call_string__mixin': flow_ref_call_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
