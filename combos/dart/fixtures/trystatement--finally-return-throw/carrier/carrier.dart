import 'package:rivus_bench_rt/rt.dart';

int gflow_frt_thrown__pkg(int a, int b, int e, int c) {
  p('carrier/carrier.dart:3:5 gflow_frt_thrown__pkg');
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

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:18:6 ctxPkgE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__pkg(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_cond__pkg(int a, int b, int e, int c) {
  p('carrier/carrier.dart:35:5 gflow_frt_cond__pkg');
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

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:50:6 ctxPkgI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__pkg(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gctrl_1__pkg(int a, int b, int e, int c) {
  p('carrier/carrier.dart:67:5 gctrl_1__pkg');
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

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:82:6 ctxPkgC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__pkg(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

String gflow_frt_thrown_string__pkg(String a, String b, String e, int c) {
  p('carrier/carrier.dart:99:8 gflow_frt_thrown_string__pkg');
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

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:114:6 ctxPkgSE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__pkg(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gctrl_2__pkg(String a, String b, String e, int c) {
  p('carrier/carrier.dart:131:8 gctrl_2__pkg');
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

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:146:6 ctxPkgSC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__pkg(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}
