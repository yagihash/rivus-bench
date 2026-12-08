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

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:18:5 ctxPkgE');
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
  return x;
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

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:50:5 ctxPkgI');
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
  return x;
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

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:82:5 ctxPkgC');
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
  return x;
}
