import 'package:rivus_bench_rt/rt.dart';

int fflow_return_early__pkg(int v, int w, int c) {
  p('carrier/carrier.dart:3:5 fflow_return_early__pkg');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__pkg(a, b, c);
  sink(r);
}

int fflow_return_cond__pkg(int v, int w, int c) {
  p('carrier/carrier.dart:21:5 fflow_return_cond__pkg');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__pkg(a, b, c);
  sink(r);
}

int fctrl_1__pkg(int v, int w, int c) {
  p('carrier/carrier.dart:39:5 fctrl_1__pkg');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__pkg(a, b, c);
  sink(r);
}

String fflow_return_early_string__pkg(String v, String w, int c) {
  p('carrier/carrier.dart:57:8 fflow_return_early_string__pkg');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:65:6 ctxPkgSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__pkg(a, b, c);
  sinkString(r);
}

String fctrl_2__pkg(String v, String w, int c) {
  p('carrier/carrier.dart:75:8 fctrl_2__pkg');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:83:6 ctxPkgSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__pkg(a, b, c);
  sinkString(r);
}
