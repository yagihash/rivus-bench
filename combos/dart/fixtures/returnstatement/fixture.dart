import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__call(int v, int w, int c) {
  p('fixture.dart:13:5 fflow_return_early__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:21:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__call(a, b, c);
  sink(r);
}

void flow_return_early__call() {
  p('fixture.dart:31:6 flow_return_early__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int fflow_return_early__generic(int v, int w, int c) {
  p('fixture.dart:37:5 fflow_return_early__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__generic() {
  p('fixture.dart:45:6 flow_return_early__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:51:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__generic(a, b, c);
  sink(r);
}

int fflow_return_early__file(int v, int w, int c) {
  p('fixture.dart:62:5 fflow_return_early__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__file() {
  p('fixture.dart:70:6 flow_return_early__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_return_early__pkg() {
  p('fixture.dart:76:6 flow_return_early__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int fflow_return_early__closure(int v, int w, int c) {
  p('fixture.dart:82:5 fflow_return_early__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__closure() {
  p('fixture.dart:90:6 flow_return_early__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:93:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__closure(a, b, c);
    sink(r);
  };
  ctxCl();
}

int fflow_return_early__iface(int v, int w, int c) {
  p('fixture.dart:105:5 fflow_return_early__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:118:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__iface(a, b, c);
    sink(r);
  }
}

void flow_return_early__iface() {
  p('fixture.dart:129:6 flow_return_early__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int fflow_return_early__field(int v, int w, int c) {
  p('fixture.dart:136:5 fflow_return_early__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxE {
  int f = 0;
}

void flow_return_early__field() {
  p('fixture.dart:148:6 flow_return_early__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__field(a, b, c);
  sink(r);
}

int fflow_return_early__elem(int v, int w, int c) {
  p('fixture.dart:162:5 fflow_return_early__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early__elem() {
  p('fixture.dart:170:6 flow_return_early__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__elem(a, b, c);
  sink(r);
}

int fflow_return_cond__call(int v, int w, int c) {
  p('fixture.dart:183:5 fflow_return_cond__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:191:6 ctxCallI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__call(a, b, c);
  sink(r);
}

void flow_return_cond__call() {
  p('fixture.dart:201:6 flow_return_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int fflow_return_cond__generic(int v, int w, int c) {
  p('fixture.dart:207:5 fflow_return_cond__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__generic() {
  p('fixture.dart:215:6 flow_return_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:221:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__generic(a, b, c);
  sink(r);
}

int fflow_return_cond__file(int v, int w, int c) {
  p('fixture.dart:232:5 fflow_return_cond__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__file() {
  p('fixture.dart:240:6 flow_return_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_return_cond__pkg() {
  p('fixture.dart:246:6 flow_return_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

int fflow_return_cond__closure(int v, int w, int c) {
  p('fixture.dart:252:5 fflow_return_cond__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__closure() {
  p('fixture.dart:260:6 flow_return_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:263:17 func-lit');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__closure(a, b, c);
    sink(r);
  };
  ctxCl();
}

int fflow_return_cond__iface(int v, int w, int c) {
  p('fixture.dart:275:5 fflow_return_cond__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:288:8 CtxImplI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__iface(a, b, c);
    sink(r);
  }
}

void flow_return_cond__iface() {
  p('fixture.dart:299:6 flow_return_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int fflow_return_cond__field(int v, int w, int c) {
  p('fixture.dart:306:5 fflow_return_cond__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxI {
  int f = 0;
}

void flow_return_cond__field() {
  p('fixture.dart:318:6 flow_return_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__field(a, b, c);
  sink(r);
}

int fflow_return_cond__elem(int v, int w, int c) {
  p('fixture.dart:332:5 fflow_return_cond__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_cond__elem() {
  p('fixture.dart:340:6 flow_return_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__elem(a, b, c);
  sink(r);
}

int fctrl_1__call(int v, int w, int c) {
  p('fixture.dart:353:5 fctrl_1__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:361:6 ctxCallC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__call(a, b, c);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:371:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int fctrl_1__generic(int v, int w, int c) {
  p('fixture.dart:377:5 fctrl_1__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__generic() {
  p('fixture.dart:385:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:391:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__generic(a, b, c);
  sink(r);
}

int fctrl_1__file(int v, int w, int c) {
  p('fixture.dart:402:5 fctrl_1__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__file() {
  p('fixture.dart:410:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:416:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int fctrl_1__closure(int v, int w, int c) {
  p('fixture.dart:422:5 fctrl_1__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__closure() {
  p('fixture.dart:430:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:433:17 func-lit');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__closure(a, b, c);
    sink(r);
  };
  ctxCl();
}

int fctrl_1__iface(int v, int w, int c) {
  p('fixture.dart:445:5 fctrl_1__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:458:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__iface(a, b, c);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:469:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int fctrl_1__field(int v, int w, int c) {
  p('fixture.dart:476:5 fctrl_1__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:488:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__field(a, b, c);
  sink(r);
}

int fctrl_1__elem(int v, int w, int c) {
  p('fixture.dart:502:5 fctrl_1__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_1__elem() {
  p('fixture.dart:510:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__elem(a, b, c);
  sink(r);
}

String fflow_return_early_string__call(String v, String w, int c) {
  p('fixture.dart:523:8 fflow_return_early_string__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:531:6 ctxCallSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__call(a, b, c);
  sinkString(r);
}

void flow_return_early_string__call() {
  p('fixture.dart:541:6 flow_return_early_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String fflow_return_early_string__generic(String v, String w, int c) {
  p('fixture.dart:547:8 fflow_return_early_string__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early_string__generic() {
  p('fixture.dart:555:6 flow_return_early_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:561:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__generic(a, b, c);
  sinkString(r);
}

String fflow_return_early_string__file(String v, String w, int c) {
  p('fixture.dart:572:8 fflow_return_early_string__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early_string__file() {
  p('fixture.dart:580:6 flow_return_early_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_return_early_string__pkg() {
  p('fixture.dart:586:6 flow_return_early_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String fflow_return_early_string__closure(String v, String w, int c) {
  p('fixture.dart:592:8 fflow_return_early_string__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early_string__closure() {
  p('fixture.dart:600:6 flow_return_early_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:603:17 func-lit');
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    final r = fflow_return_early_string__closure(a, b, c);
    sinkString(r);
  };
  ctxCl();
}

String fflow_return_early_string__iface(String v, String w, int c) {
  p('fixture.dart:615:8 fflow_return_early_string__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:628:8 CtxImplSE.run');
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    final r = fflow_return_early_string__iface(a, b, c);
    sinkString(r);
  }
}

void flow_return_early_string__iface() {
  p('fixture.dart:639:6 flow_return_early_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String fflow_return_early_string__field(String v, String w, int c) {
  p('fixture.dart:646:8 fflow_return_early_string__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxSE {
  String f = "";
}

void flow_return_early_string__field() {
  p('fixture.dart:658:6 flow_return_early_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__field(a, b, c);
  sinkString(r);
}

String fflow_return_early_string__elem(String v, String w, int c) {
  p('fixture.dart:672:8 fflow_return_early_string__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void flow_return_early_string__elem() {
  p('fixture.dart:680:6 flow_return_early_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__elem(a, b, c);
  sinkString(r);
}

String fctrl_2__call(String v, String w, int c) {
  p('fixture.dart:693:8 fctrl_2__call');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:701:6 ctxCallSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__call(a, b, c);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:711:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String fctrl_2__generic(String v, String w, int c) {
  p('fixture.dart:717:8 fctrl_2__generic');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_2__generic() {
  p('fixture.dart:725:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:731:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__generic(a, b, c);
  sinkString(r);
}

String fctrl_2__file(String v, String w, int c) {
  p('fixture.dart:742:8 fctrl_2__file');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_2__file() {
  p('fixture.dart:750:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:756:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String fctrl_2__closure(String v, String w, int c) {
  p('fixture.dart:762:8 fctrl_2__closure');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_2__closure() {
  p('fixture.dart:770:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:773:17 func-lit');
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_2__closure(a, b, c);
    sinkString(r);
  };
  ctxCl();
}

String fctrl_2__iface(String v, String w, int c) {
  p('fixture.dart:785:8 fctrl_2__iface');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:798:8 CtxImplSC.run');
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_2__iface(a, b, c);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:809:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String fctrl_2__field(String v, String w, int c) {
  p('fixture.dart:816:8 fctrl_2__field');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:828:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__field(a, b, c);
  sinkString(r);
}

String fctrl_2__elem(String v, String w, int c) {
  p('fixture.dart:842:8 fctrl_2__elem');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctrl_2__elem() {
  p('fixture.dart:850:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__elem(a, b, c);
  sinkString(r);
}

int fflow_return_early__mixin(int v, int w, int c) {
  p('fixture.dart:863:5 fflow_return_early__mixin');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:872:8 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__mixin(a, b, c);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_return_early__mixin() {
  p('fixture.dart:885:6 flow_return_early__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int fflow_return_cond__mixin(int v, int w, int c) {
  p('fixture.dart:892:5 fflow_return_cond__mixin');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:901:8 CtxMixinI.run');
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__mixin(a, b, c);
    sink(r);
  }
}

class CtxHostI with CtxMixinI {}

void flow_return_cond__mixin() {
  p('fixture.dart:914:6 flow_return_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

int fctrl_1__mixin(int v, int w, int c) {
  p('fixture.dart:921:5 fctrl_1__mixin');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:930:8 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__mixin(a, b, c);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:943:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String fflow_return_early_string__mixin(String v, String w, int c) {
  p('fixture.dart:950:8 fflow_return_early_string__mixin');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:959:8 CtxMixinSE.run');
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    final r = fflow_return_early_string__mixin(a, b, c);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_return_early_string__mixin() {
  p('fixture.dart:972:6 flow_return_early_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String fctrl_2__mixin(String v, String w, int c) {
  p('fixture.dart:979:8 fctrl_2__mixin');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:988:8 CtxMixinSC.run');
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_2__mixin(a, b, c);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1001:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__call': flow_return_early__call, 'flow_return_early__generic': flow_return_early__generic, 'flow_return_early__file': flow_return_early__file, 'flow_return_early__pkg': flow_return_early__pkg, 'flow_return_early__closure': flow_return_early__closure, 'flow_return_early__iface': flow_return_early__iface, 'flow_return_early__field': flow_return_early__field, 'flow_return_early__elem': flow_return_early__elem, 'flow_return_cond__call': flow_return_cond__call, 'flow_return_cond__generic': flow_return_cond__generic, 'flow_return_cond__file': flow_return_cond__file, 'flow_return_cond__pkg': flow_return_cond__pkg, 'flow_return_cond__closure': flow_return_cond__closure, 'flow_return_cond__iface': flow_return_cond__iface, 'flow_return_cond__field': flow_return_cond__field, 'flow_return_cond__elem': flow_return_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_return_early_string__call': flow_return_early_string__call, 'flow_return_early_string__generic': flow_return_early_string__generic, 'flow_return_early_string__file': flow_return_early_string__file, 'flow_return_early_string__pkg': flow_return_early_string__pkg, 'flow_return_early_string__closure': flow_return_early_string__closure, 'flow_return_early_string__iface': flow_return_early_string__iface, 'flow_return_early_string__field': flow_return_early_string__field, 'flow_return_early_string__elem': flow_return_early_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_return_early__mixin': flow_return_early__mixin, 'flow_return_cond__mixin': flow_return_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_return_early_string__mixin': flow_return_early_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
