import 'package:rivus_bench_rt/rt.dart';

int gflow_frt_thrown__xmod(int a, int b, int e, int c) {
  p('lib/lib/carrier.dart:3:5 gflow_frt_thrown__xmod');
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

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:18:6 ctxXmodE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__xmod(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_cond__xmod(int a, int b, int e, int c) {
  p('lib/lib/carrier.dart:35:5 gflow_frt_cond__xmod');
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

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:50:6 ctxXmodI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__xmod(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gctrl_1__xmod(int a, int b, int e, int c) {
  p('lib/lib/carrier.dart:67:5 gctrl_1__xmod');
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

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:82:6 ctxXmodC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__xmod(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

String gflow_frt_thrown_string__xmod(String a, String b, String e, int c) {
  p('lib/lib/carrier.dart:99:8 gflow_frt_thrown_string__xmod');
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

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:114:6 ctxXmodSE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__xmod(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gctrl_2__xmod(String a, String b, String e, int c) {
  p('lib/lib/carrier.dart:131:8 gctrl_2__xmod');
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

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:146:6 ctxXmodSC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__xmod(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}
