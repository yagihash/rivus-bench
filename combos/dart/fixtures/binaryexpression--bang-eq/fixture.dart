import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int kflow_left__call(int v) {
  p('fixture.dart:13:5 kflow_left__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:20:6 ctxCallI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__call(l0);
  final rr = kflow_left__call(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

void flow_left__call() {
  p('fixture.dart:31:6 flow_left__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int kflow_left__generic(int v) {
  p('fixture.dart:37:5 kflow_left__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__generic() {
  p('fixture.dart:44:6 flow_left__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:50:6 ctxGenI');
  final int ctxSrc = ctxP;
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__generic(l0);
  final rr = kflow_left__generic(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kflow_left__file(int v) {
  p('fixture.dart:62:5 kflow_left__file');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__file() {
  p('fixture.dart:69:6 flow_left__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_left__pkg() {
  p('fixture.dart:75:6 flow_left__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

int kflow_left__closure(int v) {
  p('fixture.dart:81:5 kflow_left__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__closure() {
  p('fixture.dart:88:6 flow_left__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:91:17 func-lit');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__closure(l0);
    final rr = kflow_left__closure(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

int kflow_left__iface(int v) {
  p('fixture.dart:104:5 kflow_left__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:116:8 CtxImplI.run');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__iface(l0);
    final rr = kflow_left__iface(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

void flow_left__iface() {
  p('fixture.dart:128:6 flow_left__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int kflow_left__field(int v) {
  p('fixture.dart:135:5 kflow_left__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxI {
  int f = 0;
}

void flow_left__field() {
  p('fixture.dart:146:6 flow_left__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__field(l0);
  final rr = kflow_left__field(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kflow_left__elem(int v) {
  p('fixture.dart:161:5 kflow_left__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void flow_left__elem() {
  p('fixture.dart:168:6 flow_left__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__elem(l0);
  final rr = kflow_left__elem(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kctrl_1__call(int v) {
  p('fixture.dart:182:5 kctrl_1__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:189:6 ctxCallC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__call(l0);
  final rr = kctrl_1__call(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

void ctrl_1__call() {
  p('fixture.dart:200:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int kctrl_1__generic(int v) {
  p('fixture.dart:206:5 kctrl_1__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__generic() {
  p('fixture.dart:213:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:219:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__generic(l0);
  final rr = kctrl_1__generic(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kctrl_1__file(int v) {
  p('fixture.dart:231:5 kctrl_1__file');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__file() {
  p('fixture.dart:238:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:244:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int kctrl_1__closure(int v) {
  p('fixture.dart:250:5 kctrl_1__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__closure() {
  p('fixture.dart:257:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:260:17 func-lit');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__closure(l0);
    final rr = kctrl_1__closure(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

int kctrl_1__iface(int v) {
  p('fixture.dart:273:5 kctrl_1__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:285:8 CtxImplC.run');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__iface(l0);
    final rr = kctrl_1__iface(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:297:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int kctrl_1__field(int v) {
  p('fixture.dart:304:5 kctrl_1__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:315:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__field(l0);
  final rr = kctrl_1__field(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kctrl_1__elem(int v) {
  p('fixture.dart:330:5 kctrl_1__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctrl_1__elem() {
  p('fixture.dart:337:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__elem(l0);
  final rr = kctrl_1__elem(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

String kflow_left_string__call(String v) {
  p('fixture.dart:351:8 kflow_left_string__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctxCallSI(String ctxSrc) {
  p('fixture.dart:358:6 ctxCallSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__call(l0);
  final rr = kflow_left_string__call(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

void flow_left_string__call() {
  p('fixture.dart:369:6 flow_left_string__call');
  final ctxS = sourceString();
  ctxCallSI(ctxS);
}

String kflow_left_string__generic(String v) {
  p('fixture.dart:375:8 kflow_left_string__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void flow_left_string__generic() {
  p('fixture.dart:382:6 flow_left_string__generic');
  final ctxS = sourceString();
  ctxGenSI(ctxS);
}

void ctxGenSI<T extends String>(T ctxP) {
  p('fixture.dart:388:6 ctxGenSI');
  final String ctxSrc = ctxP;
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__generic(l0);
  final rr = kflow_left_string__generic(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

String kflow_left_string__file(String v) {
  p('fixture.dart:400:8 kflow_left_string__file');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void flow_left_string__file() {
  p('fixture.dart:407:6 flow_left_string__file');
  final ctxS = sourceString();
  ctxFileSI(ctxS);
}

void flow_left_string__pkg() {
  p('fixture.dart:413:6 flow_left_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSI(ctxS);
}

String kflow_left_string__closure(String v) {
  p('fixture.dart:419:8 kflow_left_string__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void flow_left_string__closure() {
  p('fixture.dart:426:6 flow_left_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:429:17 func-lit');
    final u = "c30";
    final l0 = ctxSrc;
    final r0 = "c20";
    final l = kflow_left_string__closure(l0);
    final rr = kflow_left_string__closure(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

String kflow_left_string__iface(String v) {
  p('fixture.dart:442:8 kflow_left_string__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

abstract class CtxRunnerSI {
  void run(String src);
}

class CtxImplSI implements CtxRunnerSI {
  void run(String ctxSrc) {
    p('fixture.dart:454:8 CtxImplSI.run');
    final u = "c30";
    final l0 = ctxSrc;
    final r0 = "c20";
    final l = kflow_left_string__iface(l0);
    final rr = kflow_left_string__iface(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

void flow_left_string__iface() {
  p('fixture.dart:466:6 flow_left_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSI ctxR = CtxImplSI();
  ctxR.run(ctxS);
}

String kflow_left_string__field(String v) {
  p('fixture.dart:473:8 kflow_left_string__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

class CtxBoxSI {
  String f = "";
}

void flow_left_string__field() {
  p('fixture.dart:484:6 flow_left_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__field(l0);
  final rr = kflow_left_string__field(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

String kflow_left_string__elem(String v) {
  p('fixture.dart:499:8 kflow_left_string__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void flow_left_string__elem() {
  p('fixture.dart:506:6 flow_left_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__elem(l0);
  final rr = kflow_left_string__elem(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

String kctrl_2__call(String v) {
  p('fixture.dart:520:8 kctrl_2__call');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:527:6 ctxCallSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__call(l0);
  final rr = kctrl_2__call(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

void ctrl_2__call() {
  p('fixture.dart:538:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String kctrl_2__generic(String v) {
  p('fixture.dart:544:8 kctrl_2__generic');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctrl_2__generic() {
  p('fixture.dart:551:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:557:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__generic(l0);
  final rr = kctrl_2__generic(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

String kctrl_2__file(String v) {
  p('fixture.dart:569:8 kctrl_2__file');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctrl_2__file() {
  p('fixture.dart:576:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:582:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String kctrl_2__closure(String v) {
  p('fixture.dart:588:8 kctrl_2__closure');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctrl_2__closure() {
  p('fixture.dart:595:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:598:17 func-lit');
    final u = ctxSrc;
    final l0 = "c10";
    final r0 = "c20";
    final l = kctrl_2__closure(l0);
    final rr = kctrl_2__closure(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  };
  ctxCl();
}

String kctrl_2__iface(String v) {
  p('fixture.dart:611:8 kctrl_2__iface');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:623:8 CtxImplSC.run');
    final u = ctxSrc;
    final l0 = "c10";
    final r0 = "c20";
    final l = kctrl_2__iface(l0);
    final rr = kctrl_2__iface(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:635:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String kctrl_2__field(String v) {
  p('fixture.dart:642:8 kctrl_2__field');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:653:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__field(l0);
  final rr = kctrl_2__field(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

String kctrl_2__elem(String v) {
  p('fixture.dart:668:8 kctrl_2__elem');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctrl_2__elem() {
  p('fixture.dart:675:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__elem(l0);
  final rr = kctrl_2__elem(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kflow_left__mixin(int v) {
  p('fixture.dart:689:5 kflow_left__mixin');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:697:8 CtxMixinI.run');
    final u = 30;
    final l0 = ctxSrc;
    final r0 = 20;
    final l = kflow_left__mixin(l0);
    final rr = kflow_left__mixin(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

class CtxHostI with CtxMixinI {}

void flow_left__mixin() {
  p('fixture.dart:711:6 flow_left__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

int kctrl_1__mixin(int v) {
  p('fixture.dart:718:5 kctrl_1__mixin');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:726:8 CtxMixinC.run');
    final u = ctxSrc;
    final l0 = 10;
    final r0 = 20;
    final l = kctrl_1__mixin(l0);
    final rr = kctrl_1__mixin(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:740:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String kflow_left_string__mixin(String v) {
  p('fixture.dart:747:8 kflow_left_string__mixin');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

mixin CtxMixinSI {
  void run(String ctxSrc) {
    p('fixture.dart:755:8 CtxMixinSI.run');
    final u = "c30";
    final l0 = ctxSrc;
    final r0 = "c20";
    final l = kflow_left_string__mixin(l0);
    final rr = kflow_left_string__mixin(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

class CtxHostSI with CtxMixinSI {}

void flow_left_string__mixin() {
  p('fixture.dart:769:6 flow_left_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSI();
  ctxH.run(ctxS);
}

String kctrl_2__mixin(String v) {
  p('fixture.dart:776:8 kctrl_2__mixin');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:784:8 CtxMixinSC.run');
    final u = ctxSrc;
    final l0 = "c10";
    final r0 = "c20";
    final l = kctrl_2__mixin(l0);
    final rr = kctrl_2__mixin(r0);
    final r = l != rr;
    sink(r ? 1 : 0);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:798:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_left__call': flow_left__call, 'flow_left__generic': flow_left__generic, 'flow_left__file': flow_left__file, 'flow_left__pkg': flow_left__pkg, 'flow_left__closure': flow_left__closure, 'flow_left__iface': flow_left__iface, 'flow_left__field': flow_left__field, 'flow_left__elem': flow_left__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_left_string__call': flow_left_string__call, 'flow_left_string__generic': flow_left_string__generic, 'flow_left_string__file': flow_left_string__file, 'flow_left_string__pkg': flow_left_string__pkg, 'flow_left_string__closure': flow_left_string__closure, 'flow_left_string__iface': flow_left_string__iface, 'flow_left_string__field': flow_left_string__field, 'flow_left_string__elem': flow_left_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_left__mixin': flow_left__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_left_string__mixin': flow_left_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
