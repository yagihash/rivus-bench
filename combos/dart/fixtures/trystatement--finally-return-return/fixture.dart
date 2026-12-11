import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frr_try__call(int a, int b, int e, int c) {
  p('fixture.dart:13:5 gflow_frr_try__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:28:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__call(a, b, e, c);
  sink(r);
}

void flow_frr_try__call() {
  p('fixture.dart:39:6 flow_frr_try__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int gflow_frr_try__generic(int a, int b, int e, int c) {
  p('fixture.dart:45:5 gflow_frr_try__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__generic() {
  p('fixture.dart:60:6 flow_frr_try__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:66:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__generic(a, b, e, c);
  sink(r);
}

int gflow_frr_try__file(int a, int b, int e, int c) {
  p('fixture.dart:78:5 gflow_frr_try__file');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__file() {
  p('fixture.dart:93:6 flow_frr_try__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_frr_try__pkg() {
  p('fixture.dart:99:6 flow_frr_try__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int gflow_frr_try__closure(int a, int b, int e, int c) {
  p('fixture.dart:105:5 gflow_frr_try__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__closure() {
  p('fixture.dart:120:6 flow_frr_try__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:123:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__closure(a, b, e, c);
    sink(r);
  };
  ctxCl();
}

int gflow_frr_try__iface(int a, int b, int e, int c) {
  p('fixture.dart:136:5 gflow_frr_try__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:156:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__iface(a, b, e, c);
    sink(r);
  }
}

void flow_frr_try__iface() {
  p('fixture.dart:168:6 flow_frr_try__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int gflow_frr_try__field(int a, int b, int e, int c) {
  p('fixture.dart:175:5 gflow_frr_try__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxE {
  int f = 0;
}

void flow_frr_try__field() {
  p('fixture.dart:194:6 flow_frr_try__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__field(a, b, e, c);
  sink(r);
}

int gflow_frr_try__elem(int a, int b, int e, int c) {
  p('fixture.dart:209:5 gflow_frr_try__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try__elem() {
  p('fixture.dart:224:6 flow_frr_try__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__elem(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__call(int a, int b, int e, int c) {
  p('fixture.dart:238:5 gflow_frr_cond__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:253:6 ctxCallI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__call(a, b, e, c);
  sink(r);
}

void flow_frr_cond__call() {
  p('fixture.dart:264:6 flow_frr_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int gflow_frr_cond__generic(int a, int b, int e, int c) {
  p('fixture.dart:270:5 gflow_frr_cond__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__generic() {
  p('fixture.dart:285:6 flow_frr_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:291:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__generic(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__file(int a, int b, int e, int c) {
  p('fixture.dart:303:5 gflow_frr_cond__file');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__file() {
  p('fixture.dart:318:6 flow_frr_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_frr_cond__pkg() {
  p('fixture.dart:324:6 flow_frr_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

int gflow_frr_cond__closure(int a, int b, int e, int c) {
  p('fixture.dart:330:5 gflow_frr_cond__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__closure() {
  p('fixture.dart:345:6 flow_frr_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:348:17 func-lit');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__closure(a, b, e, c);
    sink(r);
  };
  ctxCl();
}

int gflow_frr_cond__iface(int a, int b, int e, int c) {
  p('fixture.dart:361:5 gflow_frr_cond__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:381:8 CtxImplI.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__iface(a, b, e, c);
    sink(r);
  }
}

void flow_frr_cond__iface() {
  p('fixture.dart:393:6 flow_frr_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int gflow_frr_cond__field(int a, int b, int e, int c) {
  p('fixture.dart:400:5 gflow_frr_cond__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxI {
  int f = 0;
}

void flow_frr_cond__field() {
  p('fixture.dart:419:6 flow_frr_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__field(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__elem(int a, int b, int e, int c) {
  p('fixture.dart:434:5 gflow_frr_cond__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond__elem() {
  p('fixture.dart:449:6 flow_frr_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__elem(a, b, e, c);
  sink(r);
}

int gctrl_1__call(int a, int b, int e, int c) {
  p('fixture.dart:463:5 gctrl_1__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:478:6 ctxCallC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__call(a, b, e, c);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:489:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int gctrl_1__generic(int a, int b, int e, int c) {
  p('fixture.dart:495:5 gctrl_1__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__generic() {
  p('fixture.dart:510:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:516:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__generic(a, b, e, c);
  sink(r);
}

int gctrl_1__file(int a, int b, int e, int c) {
  p('fixture.dart:528:5 gctrl_1__file');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__file() {
  p('fixture.dart:543:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:549:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int gctrl_1__closure(int a, int b, int e, int c) {
  p('fixture.dart:555:5 gctrl_1__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__closure() {
  p('fixture.dart:570:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:573:17 func-lit');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__closure(a, b, e, c);
    sink(r);
  };
  ctxCl();
}

int gctrl_1__iface(int a, int b, int e, int c) {
  p('fixture.dart:586:5 gctrl_1__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:606:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__iface(a, b, e, c);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:618:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int gctrl_1__field(int a, int b, int e, int c) {
  p('fixture.dart:625:5 gctrl_1__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:644:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__field(a, b, e, c);
  sink(r);
}

int gctrl_1__elem(int a, int b, int e, int c) {
  p('fixture.dart:659:5 gctrl_1__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__elem() {
  p('fixture.dart:674:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__elem(a, b, e, c);
  sink(r);
}

String gflow_frr_try_string__call(String a, String b, String e, int c) {
  p('fixture.dart:688:8 gflow_frr_try_string__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:703:6 ctxCallSE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__call(a, b, e, c);
  sinkString(r);
}

void flow_frr_try_string__call() {
  p('fixture.dart:714:6 flow_frr_try_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String gflow_frr_try_string__generic(String a, String b, String e, int c) {
  p('fixture.dart:720:8 gflow_frr_try_string__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try_string__generic() {
  p('fixture.dart:735:6 flow_frr_try_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:741:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__generic(a, b, e, c);
  sinkString(r);
}

String gflow_frr_try_string__file(String a, String b, String e, int c) {
  p('fixture.dart:753:8 gflow_frr_try_string__file');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try_string__file() {
  p('fixture.dart:768:6 flow_frr_try_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_frr_try_string__pkg() {
  p('fixture.dart:774:6 flow_frr_try_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String gflow_frr_try_string__closure(String a, String b, String e, int c) {
  p('fixture.dart:780:8 gflow_frr_try_string__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try_string__closure() {
  p('fixture.dart:795:6 flow_frr_try_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:798:17 func-lit');
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    final r = gflow_frr_try_string__closure(a, b, e, c);
    sinkString(r);
  };
  ctxCl();
}

String gflow_frr_try_string__iface(String a, String b, String e, int c) {
  p('fixture.dart:811:8 gflow_frr_try_string__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:831:8 CtxImplSE.run');
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    final r = gflow_frr_try_string__iface(a, b, e, c);
    sinkString(r);
  }
}

void flow_frr_try_string__iface() {
  p('fixture.dart:843:6 flow_frr_try_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String gflow_frr_try_string__field(String a, String b, String e, int c) {
  p('fixture.dart:850:8 gflow_frr_try_string__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxSE {
  String f = "";
}

void flow_frr_try_string__field() {
  p('fixture.dart:869:6 flow_frr_try_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__field(a, b, e, c);
  sinkString(r);
}

String gflow_frr_try_string__elem(String a, String b, String e, int c) {
  p('fixture.dart:884:8 gflow_frr_try_string__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try_string__elem() {
  p('fixture.dart:899:6 flow_frr_try_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__elem(a, b, e, c);
  sinkString(r);
}

String gctrl_2__call(String a, String b, String e, int c) {
  p('fixture.dart:913:8 gctrl_2__call');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:928:6 ctxCallSC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__call(a, b, e, c);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:939:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String gctrl_2__generic(String a, String b, String e, int c) {
  p('fixture.dart:945:8 gctrl_2__generic');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_2__generic() {
  p('fixture.dart:960:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:966:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__generic(a, b, e, c);
  sinkString(r);
}

String gctrl_2__file(String a, String b, String e, int c) {
  p('fixture.dart:978:8 gctrl_2__file');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_2__file() {
  p('fixture.dart:993:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:999:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String gctrl_2__closure(String a, String b, String e, int c) {
  p('fixture.dart:1005:8 gctrl_2__closure');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_2__closure() {
  p('fixture.dart:1020:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1023:17 func-lit');
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_2__closure(a, b, e, c);
    sinkString(r);
  };
  ctxCl();
}

String gctrl_2__iface(String a, String b, String e, int c) {
  p('fixture.dart:1036:8 gctrl_2__iface');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:1056:8 CtxImplSC.run');
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_2__iface(a, b, e, c);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1068:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String gctrl_2__field(String a, String b, String e, int c) {
  p('fixture.dart:1075:8 gctrl_2__field');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1094:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__field(a, b, e, c);
  sinkString(r);
}

String gctrl_2__elem(String a, String b, String e, int c) {
  p('fixture.dart:1109:8 gctrl_2__elem');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_2__elem() {
  p('fixture.dart:1124:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__elem(a, b, e, c);
  sinkString(r);
}

int gflow_frr_try__mixin(int a, int b, int e, int c) {
  p('fixture.dart:1138:5 gflow_frr_try__mixin');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1154:8 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    final r = gflow_frr_try__mixin(a, b, e, c);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_frr_try__mixin() {
  p('fixture.dart:1168:6 flow_frr_try__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int gflow_frr_cond__mixin(int a, int b, int e, int c) {
  p('fixture.dart:1175:5 gflow_frr_cond__mixin');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:1191:8 CtxMixinI.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    final r = gflow_frr_cond__mixin(a, b, e, c);
    sink(r);
  }
}

class CtxHostI with CtxMixinI {}

void flow_frr_cond__mixin() {
  p('fixture.dart:1205:6 flow_frr_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

int gctrl_1__mixin(int a, int b, int e, int c) {
  p('fixture.dart:1212:5 gctrl_1__mixin');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1228:8 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_1__mixin(a, b, e, c);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1242:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String gflow_frr_try_string__mixin(String a, String b, String e, int c) {
  p('fixture.dart:1249:8 gflow_frr_try_string__mixin');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:1265:8 CtxMixinSE.run');
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    final r = gflow_frr_try_string__mixin(a, b, e, c);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_frr_try_string__mixin() {
  p('fixture.dart:1279:6 flow_frr_try_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String gctrl_2__mixin(String a, String b, String e, int c) {
  p('fixture.dart:1286:8 gctrl_2__mixin');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1302:8 CtxMixinSC.run');
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    final r = gctrl_2__mixin(a, b, e, c);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1316:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try__call': flow_frr_try__call, 'flow_frr_try__generic': flow_frr_try__generic, 'flow_frr_try__file': flow_frr_try__file, 'flow_frr_try__pkg': flow_frr_try__pkg, 'flow_frr_try__closure': flow_frr_try__closure, 'flow_frr_try__iface': flow_frr_try__iface, 'flow_frr_try__field': flow_frr_try__field, 'flow_frr_try__elem': flow_frr_try__elem, 'flow_frr_cond__call': flow_frr_cond__call, 'flow_frr_cond__generic': flow_frr_cond__generic, 'flow_frr_cond__file': flow_frr_cond__file, 'flow_frr_cond__pkg': flow_frr_cond__pkg, 'flow_frr_cond__closure': flow_frr_cond__closure, 'flow_frr_cond__iface': flow_frr_cond__iface, 'flow_frr_cond__field': flow_frr_cond__field, 'flow_frr_cond__elem': flow_frr_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_frr_try_string__call': flow_frr_try_string__call, 'flow_frr_try_string__generic': flow_frr_try_string__generic, 'flow_frr_try_string__file': flow_frr_try_string__file, 'flow_frr_try_string__pkg': flow_frr_try_string__pkg, 'flow_frr_try_string__closure': flow_frr_try_string__closure, 'flow_frr_try_string__iface': flow_frr_try_string__iface, 'flow_frr_try_string__field': flow_frr_try_string__field, 'flow_frr_try_string__elem': flow_frr_try_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_frr_try__mixin': flow_frr_try__mixin, 'flow_frr_cond__mixin': flow_frr_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_frr_try_string__mixin': flow_frr_try_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
