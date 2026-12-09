import 'package:rivus_bench_rt/rt.dart';

int gflow_frr_try__xmod(int a, int b, int e, int c) {
  p('lib/lib/carrier.dart:3:5 gflow_frr_try__xmod');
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

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:18:6 ctxXmodE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__xmod(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__xmod(int a, int b, int e, int c) {
  p('lib/lib/carrier.dart:29:5 gflow_frr_cond__xmod');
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

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:44:6 ctxXmodI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__xmod(a, b, e, c);
  sink(r);
}

int gctrl_1__xmod(int a, int b, int e, int c) {
  p('lib/lib/carrier.dart:55:5 gctrl_1__xmod');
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

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:70:6 ctxXmodC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__xmod(a, b, e, c);
  sink(r);
}

String gflow_frr_try_string__xmod(String a, String b, String e, int c) {
  p('lib/lib/carrier.dart:81:8 gflow_frr_try_string__xmod');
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

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:96:6 ctxXmodSE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__xmod(a, b, e, c);
  sinkString(r);
}

String gctrl_2__xmod(String a, String b, String e, int c) {
  p('lib/lib/carrier.dart:107:8 gctrl_2__xmod');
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

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:122:6 ctxXmodSC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__xmod(a, b, e, c);
  sinkString(r);
}
