import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg__call {
  int m(int a) {
    p('fixture.dart:14:7 Fxflow_null_aware_arg__call.m');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:20:6 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__call();
  final Fxflow_null_aware_arg__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void flow_null_aware_arg__call() {
  p('fixture.dart:31:6 flow_null_aware_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_null_aware_arg__generic {
  int m(int a) {
    p('fixture.dart:38:7 Fxflow_null_aware_arg__generic.m');
    return a;
  }
}

void flow_null_aware_arg__generic() {
  p('fixture.dart:44:6 flow_null_aware_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:50:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__generic();
  final Fxflow_null_aware_arg__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_arg__file {
  int m(int a) {
    p('fixture.dart:63:7 Fxflow_null_aware_arg__file.m');
    return a;
  }
}

void flow_null_aware_arg__file() {
  p('fixture.dart:69:6 flow_null_aware_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_null_aware_arg__pkg() {
  p('fixture.dart:75:6 flow_null_aware_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_null_aware_arg__closure {
  int m(int a) {
    p('fixture.dart:82:7 Fxflow_null_aware_arg__closure.m');
    return a;
  }
}

void flow_null_aware_arg__closure() {
  p('fixture.dart:88:6 flow_null_aware_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:91:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__closure();
    final Fxflow_null_aware_arg__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  };
  ctxCl();
}

class Fxflow_null_aware_arg__iface {
  int m(int a) {
    p('fixture.dart:105:7 Fxflow_null_aware_arg__iface.m');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:116:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__iface();
    final Fxflow_null_aware_arg__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

void flow_null_aware_arg__iface() {
  p('fixture.dart:128:6 flow_null_aware_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_null_aware_arg__field {
  int m(int a) {
    p('fixture.dart:136:7 Fxflow_null_aware_arg__field.m');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_null_aware_arg__field() {
  p('fixture.dart:146:6 flow_null_aware_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__field();
  final Fxflow_null_aware_arg__field? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_arg__elem {
  int m(int a) {
    p('fixture.dart:162:7 Fxflow_null_aware_arg__elem.m');
    return a;
  }
}

void flow_null_aware_arg__elem() {
  p('fixture.dart:168:6 flow_null_aware_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__elem();
  final Fxflow_null_aware_arg__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond__call {
  int m(int a) {
    p('fixture.dart:183:7 Fxflow_null_aware_cond__call.m');
    return a;
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:189:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__call();
  final Fxflow_null_aware_cond__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void flow_null_aware_cond__call() {
  p('fixture.dart:200:6 flow_null_aware_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Fxflow_null_aware_cond__generic {
  int m(int a) {
    p('fixture.dart:207:7 Fxflow_null_aware_cond__generic.m');
    return a;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:213:6 flow_null_aware_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:219:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__generic();
  final Fxflow_null_aware_cond__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond__file {
  int m(int a) {
    p('fixture.dart:232:7 Fxflow_null_aware_cond__file.m');
    return a;
  }
}

void flow_null_aware_cond__file() {
  p('fixture.dart:238:6 flow_null_aware_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_null_aware_cond__pkg() {
  p('fixture.dart:244:6 flow_null_aware_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

class Fxflow_null_aware_cond__closure {
  int m(int a) {
    p('fixture.dart:251:7 Fxflow_null_aware_cond__closure.m');
    return a;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:257:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:260:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__closure();
    final Fxflow_null_aware_cond__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  };
  ctxCl();
}

class Fxflow_null_aware_cond__iface {
  int m(int a) {
    p('fixture.dart:274:7 Fxflow_null_aware_cond__iface.m');
    return a;
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:285:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__iface();
    final Fxflow_null_aware_cond__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

void flow_null_aware_cond__iface() {
  p('fixture.dart:297:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Fxflow_null_aware_cond__field {
  int m(int a) {
    p('fixture.dart:305:7 Fxflow_null_aware_cond__field.m');
    return a;
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_null_aware_cond__field() {
  p('fixture.dart:315:6 flow_null_aware_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__field();
  final Fxflow_null_aware_cond__field? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond__elem {
  int m(int a) {
    p('fixture.dart:331:7 Fxflow_null_aware_cond__elem.m');
    return a;
  }
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:337:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__elem();
  final Fxflow_null_aware_cond__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_1__call {
  int m(int a) {
    p('fixture.dart:352:7 Fxctrl_1__call.m');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:358:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__call();
  final Fxctrl_1__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void ctrl_1__call() {
  p('fixture.dart:369:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int m(int a) {
    p('fixture.dart:376:7 Fxctrl_1__generic.m');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:382:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:388:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__generic();
  final Fxctrl_1__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_1__file {
  int m(int a) {
    p('fixture.dart:401:7 Fxctrl_1__file.m');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:407:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:413:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int m(int a) {
    p('fixture.dart:420:7 Fxctrl_1__closure.m');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:426:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:429:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__closure();
    final Fxctrl_1__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  };
  ctxCl();
}

class Fxctrl_1__iface {
  int m(int a) {
    p('fixture.dart:443:7 Fxctrl_1__iface.m');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:454:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__iface();
    final Fxctrl_1__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:466:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fxctrl_1__field {
  int m(int a) {
    p('fixture.dart:474:7 Fxctrl_1__field.m');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:484:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__field();
  final Fxctrl_1__field? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_1__elem {
  int m(int a) {
    p('fixture.dart:500:7 Fxctrl_1__elem.m');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:506:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__elem();
  final Fxctrl_1__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_arg_string__call {
  String m(String a) {
    p('fixture.dart:521:10 Fxflow_null_aware_arg_string__call.m');
    return a;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:527:6 ctxCallSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__call();
  final Fxflow_null_aware_arg_string__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

void flow_null_aware_arg_string__call() {
  p('fixture.dart:538:6 flow_null_aware_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fxflow_null_aware_arg_string__generic {
  String m(String a) {
    p('fixture.dart:545:10 Fxflow_null_aware_arg_string__generic.m');
    return a;
  }
}

void flow_null_aware_arg_string__generic() {
  p('fixture.dart:551:6 flow_null_aware_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:557:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__generic();
  final Fxflow_null_aware_arg_string__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxflow_null_aware_arg_string__file {
  String m(String a) {
    p('fixture.dart:570:10 Fxflow_null_aware_arg_string__file.m');
    return a;
  }
}

void flow_null_aware_arg_string__file() {
  p('fixture.dart:576:6 flow_null_aware_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_null_aware_arg_string__pkg() {
  p('fixture.dart:582:6 flow_null_aware_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fxflow_null_aware_arg_string__closure {
  String m(String a) {
    p('fixture.dart:589:10 Fxflow_null_aware_arg_string__closure.m');
    return a;
  }
}

void flow_null_aware_arg_string__closure() {
  p('fixture.dart:595:6 flow_null_aware_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:598:17 func-lit');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__closure();
    final Fxflow_null_aware_arg_string__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  };
  ctxCl();
}

class Fxflow_null_aware_arg_string__iface {
  String m(String a) {
    p('fixture.dart:612:10 Fxflow_null_aware_arg_string__iface.m');
    return a;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:623:8 CtxImplSE.run');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__iface();
    final Fxflow_null_aware_arg_string__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  }
}

void flow_null_aware_arg_string__iface() {
  p('fixture.dart:635:6 flow_null_aware_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fxflow_null_aware_arg_string__field {
  String m(String a) {
    p('fixture.dart:643:10 Fxflow_null_aware_arg_string__field.m');
    return a;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_null_aware_arg_string__field() {
  p('fixture.dart:653:6 flow_null_aware_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__field();
  final Fxflow_null_aware_arg_string__field? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxflow_null_aware_arg_string__elem {
  String m(String a) {
    p('fixture.dart:669:10 Fxflow_null_aware_arg_string__elem.m');
    return a;
  }
}

void flow_null_aware_arg_string__elem() {
  p('fixture.dart:675:6 flow_null_aware_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg_string__elem();
  final Fxflow_null_aware_arg_string__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxctrl_2__call {
  String m(String a) {
    p('fixture.dart:690:10 Fxctrl_2__call.m');
    return a;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:696:6 ctxCallSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__call();
  final Fxctrl_2__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

void ctrl_2__call() {
  p('fixture.dart:707:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fxctrl_2__generic {
  String m(String a) {
    p('fixture.dart:714:10 Fxctrl_2__generic.m');
    return a;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:720:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:726:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__generic();
  final Fxctrl_2__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxctrl_2__file {
  String m(String a) {
    p('fixture.dart:739:10 Fxctrl_2__file.m');
    return a;
  }
}

void ctrl_2__file() {
  p('fixture.dart:745:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:751:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fxctrl_2__closure {
  String m(String a) {
    p('fixture.dart:758:10 Fxctrl_2__closure.m');
    return a;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:764:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:767:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__closure();
    final Fxctrl_2__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  };
  ctxCl();
}

class Fxctrl_2__iface {
  String m(String a) {
    p('fixture.dart:781:10 Fxctrl_2__iface.m');
    return a;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:792:8 CtxImplSC.run');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__iface();
    final Fxctrl_2__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  }
}

void ctrl_2__iface() {
  p('fixture.dart:804:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Fxctrl_2__field {
  String m(String a) {
    p('fixture.dart:812:10 Fxctrl_2__field.m');
    return a;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:822:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__field();
  final Fxctrl_2__field? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxctrl_2__elem {
  String m(String a) {
    p('fixture.dart:838:10 Fxctrl_2__elem.m');
    return a;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:844:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Fxctrl_2__elem();
  final Fxctrl_2__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sinkString(r ?? "");
}

class Fxflow_null_aware_arg__mixin {
  int m(int a) {
    p('fixture.dart:859:7 Fxflow_null_aware_arg__mixin.m');
    return a;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:866:8 CtxMixinE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__mixin();
    final Fxflow_null_aware_arg__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

class CtxHostE with CtxMixinE {}

void flow_null_aware_arg__mixin() {
  p('fixture.dart:880:6 flow_null_aware_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Fxflow_null_aware_cond__mixin {
  int m(int a) {
    p('fixture.dart:888:7 Fxflow_null_aware_cond__mixin.m');
    return a;
  }
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:895:8 CtxMixinI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__mixin();
    final Fxflow_null_aware_cond__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

class CtxHostI with CtxMixinI {}

void flow_null_aware_cond__mixin() {
  p('fixture.dart:909:6 flow_null_aware_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

class Fxctrl_1__mixin {
  int m(int a) {
    p('fixture.dart:917:7 Fxctrl_1__mixin.m');
    return a;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:924:8 CtxMixinC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__mixin();
    final Fxctrl_1__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:938:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fxflow_null_aware_arg_string__mixin {
  String m(String a) {
    p('fixture.dart:946:10 Fxflow_null_aware_arg_string__mixin.m');
    return a;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:953:8 CtxMixinSE.run');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg_string__mixin();
    final Fxflow_null_aware_arg_string__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_null_aware_arg_string__mixin() {
  p('fixture.dart:967:6 flow_null_aware_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Fxctrl_2__mixin {
  String m(String a) {
    p('fixture.dart:975:10 Fxctrl_2__mixin.m');
    return a;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:982:8 CtxMixinSC.run');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Fxctrl_2__mixin();
    final Fxctrl_2__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sinkString(r ?? "");
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:996:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__call': flow_null_aware_arg__call, 'flow_null_aware_arg__generic': flow_null_aware_arg__generic, 'flow_null_aware_arg__file': flow_null_aware_arg__file, 'flow_null_aware_arg__pkg': flow_null_aware_arg__pkg, 'flow_null_aware_arg__closure': flow_null_aware_arg__closure, 'flow_null_aware_arg__iface': flow_null_aware_arg__iface, 'flow_null_aware_arg__field': flow_null_aware_arg__field, 'flow_null_aware_arg__elem': flow_null_aware_arg__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__file': flow_null_aware_cond__file, 'flow_null_aware_cond__pkg': flow_null_aware_cond__pkg, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_null_aware_arg_string__call': flow_null_aware_arg_string__call, 'flow_null_aware_arg_string__generic': flow_null_aware_arg_string__generic, 'flow_null_aware_arg_string__file': flow_null_aware_arg_string__file, 'flow_null_aware_arg_string__pkg': flow_null_aware_arg_string__pkg, 'flow_null_aware_arg_string__closure': flow_null_aware_arg_string__closure, 'flow_null_aware_arg_string__iface': flow_null_aware_arg_string__iface, 'flow_null_aware_arg_string__field': flow_null_aware_arg_string__field, 'flow_null_aware_arg_string__elem': flow_null_aware_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_null_aware_arg__mixin': flow_null_aware_arg__mixin, 'flow_null_aware_cond__mixin': flow_null_aware_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_null_aware_arg_string__mixin': flow_null_aware_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
