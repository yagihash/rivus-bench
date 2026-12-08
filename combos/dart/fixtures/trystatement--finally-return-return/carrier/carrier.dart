import 'package:rivus_bench_rt/rt.dart';

int gflow_frr_try__pkg(int a, int b, int e, int c) {
  p('carrier/carrier.dart:3:5 gflow_frr_try__pkg');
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

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:18:6 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__pkg(a, b, e, c);
  sink(r);
}

int gflow_frr_cond__pkg(int a, int b, int e, int c) {
  p('carrier/carrier.dart:29:5 gflow_frr_cond__pkg');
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

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:44:6 ctxPkgI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__pkg(a, b, e, c);
  sink(r);
}

int gctrl_1__pkg(int a, int b, int e, int c) {
  p('carrier/carrier.dart:55:5 gctrl_1__pkg');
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

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:70:6 ctxPkgC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__pkg(a, b, e, c);
  sink(r);
}

String gflow_frr_try_string__pkg(String a, String b, String e, int c) {
  p('carrier/carrier.dart:81:8 gflow_frr_try_string__pkg');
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

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:96:6 ctxPkgSE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__pkg(a, b, e, c);
  sinkString(r);
}

String gctrl_2__pkg(String a, String b, String e, int c) {
  p('carrier/carrier.dart:107:8 gctrl_2__pkg');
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

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:122:6 ctxPkgSC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__pkg(a, b, e, c);
  sinkString(r);
}
