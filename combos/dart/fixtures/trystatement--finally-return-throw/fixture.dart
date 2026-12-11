import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frt_thrown__call(int a, int b, int e, int c) {
  p('fixture.dart:13:5 gflow_frt_thrown__call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__call(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

void flow_frt_thrown__call() {
  p('fixture.dart:45:6 flow_frt_thrown__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int gflow_frt_thrown__generic(int a, int b, int e, int c) {
  p('fixture.dart:51:5 gflow_frt_thrown__generic');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown__generic() {
  p('fixture.dart:66:6 flow_frt_thrown__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:72:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__generic(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_thrown__file(int a, int b, int e, int c) {
  p('fixture.dart:90:5 gflow_frt_thrown__file');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown__file() {
  p('fixture.dart:105:6 flow_frt_thrown__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_frt_thrown__pkg() {
  p('fixture.dart:111:6 flow_frt_thrown__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int gflow_frt_thrown__closure(int a, int b, int e, int c) {
  p('fixture.dart:117:5 gflow_frt_thrown__closure');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown__closure() {
  p('fixture.dart:132:6 flow_frt_thrown__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:135:17 func-lit');
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__closure(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  };
  ctxCl();
}

int gflow_frt_thrown__iface(int a, int b, int e, int c) {
  p('fixture.dart:154:5 gflow_frt_thrown__iface');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:174:8 CtxImplE.run');
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__iface(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

void flow_frt_thrown__iface() {
  p('fixture.dart:192:6 flow_frt_thrown__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int gflow_frt_thrown__field(int a, int b, int e, int c) {
  p('fixture.dart:199:5 gflow_frt_thrown__field');
  try {
    if (c >= 0 && d()) {
      throw a;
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

void flow_frt_thrown__field() {
  p('fixture.dart:218:6 flow_frt_thrown__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__field(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_thrown__elem(int a, int b, int e, int c) {
  p('fixture.dart:239:5 gflow_frt_thrown__elem');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown__elem() {
  p('fixture.dart:254:6 flow_frt_thrown__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__elem(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_cond__call(int a, int b, int e, int c) {
  p('fixture.dart:274:5 gflow_frt_cond__call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:289:6 ctxCallI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__call(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

void flow_frt_cond__call() {
  p('fixture.dart:306:6 flow_frt_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int gflow_frt_cond__generic(int a, int b, int e, int c) {
  p('fixture.dart:312:5 gflow_frt_cond__generic');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond__generic() {
  p('fixture.dart:327:6 flow_frt_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:333:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__generic(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_cond__file(int a, int b, int e, int c) {
  p('fixture.dart:351:5 gflow_frt_cond__file');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond__file() {
  p('fixture.dart:366:6 flow_frt_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_frt_cond__pkg() {
  p('fixture.dart:372:6 flow_frt_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

int gflow_frt_cond__closure(int a, int b, int e, int c) {
  p('fixture.dart:378:5 gflow_frt_cond__closure');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond__closure() {
  p('fixture.dart:393:6 flow_frt_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:396:17 func-lit');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__closure(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  };
  ctxCl();
}

int gflow_frt_cond__iface(int a, int b, int e, int c) {
  p('fixture.dart:415:5 gflow_frt_cond__iface');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:435:8 CtxImplI.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__iface(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

void flow_frt_cond__iface() {
  p('fixture.dart:453:6 flow_frt_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int gflow_frt_cond__field(int a, int b, int e, int c) {
  p('fixture.dart:460:5 gflow_frt_cond__field');
  try {
    if (c >= 0 && d()) {
      throw a;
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

void flow_frt_cond__field() {
  p('fixture.dart:479:6 flow_frt_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__field(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_cond__elem(int a, int b, int e, int c) {
  p('fixture.dart:500:5 gflow_frt_cond__elem');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond__elem() {
  p('fixture.dart:515:6 flow_frt_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__elem(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gctrl_1__call(int a, int b, int e, int c) {
  p('fixture.dart:535:5 gctrl_1__call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:550:6 ctxCallC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__call(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:567:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int gctrl_1__generic(int a, int b, int e, int c) {
  p('fixture.dart:573:5 gctrl_1__generic');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:588:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:594:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__generic(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gctrl_1__file(int a, int b, int e, int c) {
  p('fixture.dart:612:5 gctrl_1__file');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:627:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:633:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int gctrl_1__closure(int a, int b, int e, int c) {
  p('fixture.dart:639:5 gctrl_1__closure');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:654:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:657:17 func-lit');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__closure(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  };
  ctxCl();
}

int gctrl_1__iface(int a, int b, int e, int c) {
  p('fixture.dart:676:5 gctrl_1__iface');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:696:8 CtxImplC.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__iface(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:714:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int gctrl_1__field(int a, int b, int e, int c) {
  p('fixture.dart:721:5 gctrl_1__field');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:740:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__field(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gctrl_1__elem(int a, int b, int e, int c) {
  p('fixture.dart:761:5 gctrl_1__elem');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:776:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__elem(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

String gflow_frt_thrown_string__call(String a, String b, String e, int c) {
  p('fixture.dart:796:8 gflow_frt_thrown_string__call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:811:6 ctxCallSE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__call(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

void flow_frt_thrown_string__call() {
  p('fixture.dart:828:6 flow_frt_thrown_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String gflow_frt_thrown_string__generic(String a, String b, String e, int c) {
  p('fixture.dart:834:8 gflow_frt_thrown_string__generic');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown_string__generic() {
  p('fixture.dart:849:6 flow_frt_thrown_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:855:6 ctxGenSE');
  final String ctxSrc = ctxP;
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__generic(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gflow_frt_thrown_string__file(String a, String b, String e, int c) {
  p('fixture.dart:873:8 gflow_frt_thrown_string__file');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown_string__file() {
  p('fixture.dart:888:6 flow_frt_thrown_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_frt_thrown_string__pkg() {
  p('fixture.dart:894:6 flow_frt_thrown_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String gflow_frt_thrown_string__closure(String a, String b, String e, int c) {
  p('fixture.dart:900:8 gflow_frt_thrown_string__closure');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown_string__closure() {
  p('fixture.dart:915:6 flow_frt_thrown_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:918:17 func-lit');
    var x = "";
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    try {
      final r = gflow_frt_thrown_string__closure(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  };
  ctxCl();
}

String gflow_frt_thrown_string__iface(String a, String b, String e, int c) {
  p('fixture.dart:937:8 gflow_frt_thrown_string__iface');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:957:8 CtxImplSE.run');
    var x = "";
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    try {
      final r = gflow_frt_thrown_string__iface(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  }
}

void flow_frt_thrown_string__iface() {
  p('fixture.dart:975:6 flow_frt_thrown_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String gflow_frt_thrown_string__field(String a, String b, String e, int c) {
  p('fixture.dart:982:8 gflow_frt_thrown_string__field');
  try {
    if (c >= 0 && d()) {
      throw a;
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

void flow_frt_thrown_string__field() {
  p('fixture.dart:1001:6 flow_frt_thrown_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__field(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gflow_frt_thrown_string__elem(String a, String b, String e, int c) {
  p('fixture.dart:1022:8 gflow_frt_thrown_string__elem');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown_string__elem() {
  p('fixture.dart:1037:6 flow_frt_thrown_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__elem(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gctrl_2__call(String a, String b, String e, int c) {
  p('fixture.dart:1057:8 gctrl_2__call');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:1072:6 ctxCallSC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__call(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:1089:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String gctrl_2__generic(String a, String b, String e, int c) {
  p('fixture.dart:1095:8 gctrl_2__generic');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:1110:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:1116:6 ctxGenSC');
  final String ctxSrc = ctxP;
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__generic(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gctrl_2__file(String a, String b, String e, int c) {
  p('fixture.dart:1134:8 gctrl_2__file');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:1149:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:1155:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String gctrl_2__closure(String a, String b, String e, int c) {
  p('fixture.dart:1161:8 gctrl_2__closure');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:1176:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1179:17 func-lit');
    var x = "";
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_2__closure(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  };
  ctxCl();
}

String gctrl_2__iface(String a, String b, String e, int c) {
  p('fixture.dart:1198:8 gctrl_2__iface');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:1218:8 CtxImplSC.run');
    var x = "";
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_2__iface(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1236:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String gctrl_2__field(String a, String b, String e, int c) {
  p('fixture.dart:1243:8 gctrl_2__field');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:1262:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__field(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gctrl_2__elem(String a, String b, String e, int c) {
  p('fixture.dart:1283:8 gctrl_2__elem');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:1298:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__elem(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

int gflow_frt_thrown__mixin(int a, int b, int e, int c) {
  p('fixture.dart:1318:5 gflow_frt_thrown__mixin');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:1334:8 CtxMixinE.run');
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__mixin(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_frt_thrown__mixin() {
  p('fixture.dart:1354:6 flow_frt_thrown__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int gflow_frt_cond__mixin(int a, int b, int e, int c) {
  p('fixture.dart:1361:5 gflow_frt_cond__mixin');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:1377:8 CtxMixinI.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__mixin(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_frt_cond__mixin() {
  p('fixture.dart:1397:6 flow_frt_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

int gctrl_1__mixin(int a, int b, int e, int c) {
  p('fixture.dart:1404:5 gctrl_1__mixin');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:1420:8 CtxMixinC.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__mixin(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1440:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String gflow_frt_thrown_string__mixin(String a, String b, String e, int c) {
  p('fixture.dart:1447:8 gflow_frt_thrown_string__mixin');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:1463:8 CtxMixinSE.run');
    var x = "";
    final a = ctxSrc;
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = "c50";
    try {
      final r = gflow_frt_thrown_string__mixin(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_frt_thrown_string__mixin() {
  p('fixture.dart:1483:6 flow_frt_thrown_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String gctrl_2__mixin(String a, String b, String e, int c) {
  p('fixture.dart:1490:8 gctrl_2__mixin');
  try {
    if (c >= 0 && d()) {
      throw a;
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
    p('fixture.dart:1506:8 CtxMixinSC.run');
    var x = "";
    final a = "c10";
    final b = "c20";
    final e = "c30";
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_2__mixin(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as String;
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1526:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown__call': flow_frt_thrown__call, 'flow_frt_thrown__generic': flow_frt_thrown__generic, 'flow_frt_thrown__file': flow_frt_thrown__file, 'flow_frt_thrown__pkg': flow_frt_thrown__pkg, 'flow_frt_thrown__closure': flow_frt_thrown__closure, 'flow_frt_thrown__iface': flow_frt_thrown__iface, 'flow_frt_thrown__field': flow_frt_thrown__field, 'flow_frt_thrown__elem': flow_frt_thrown__elem, 'flow_frt_cond__call': flow_frt_cond__call, 'flow_frt_cond__generic': flow_frt_cond__generic, 'flow_frt_cond__file': flow_frt_cond__file, 'flow_frt_cond__pkg': flow_frt_cond__pkg, 'flow_frt_cond__closure': flow_frt_cond__closure, 'flow_frt_cond__iface': flow_frt_cond__iface, 'flow_frt_cond__field': flow_frt_cond__field, 'flow_frt_cond__elem': flow_frt_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_frt_thrown_string__call': flow_frt_thrown_string__call, 'flow_frt_thrown_string__generic': flow_frt_thrown_string__generic, 'flow_frt_thrown_string__file': flow_frt_thrown_string__file, 'flow_frt_thrown_string__pkg': flow_frt_thrown_string__pkg, 'flow_frt_thrown_string__closure': flow_frt_thrown_string__closure, 'flow_frt_thrown_string__iface': flow_frt_thrown_string__iface, 'flow_frt_thrown_string__field': flow_frt_thrown_string__field, 'flow_frt_thrown_string__elem': flow_frt_thrown_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_frt_thrown__mixin': flow_frt_thrown__mixin, 'flow_frt_cond__mixin': flow_frt_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_frt_thrown_string__mixin': flow_frt_thrown_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
