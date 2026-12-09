import 'package:rivus_bench_rt/rt.dart';

int fflow_return_early__xmod(int v, int w, int c) {
  p('lib/lib/carrier.dart:3:5 fflow_return_early__xmod');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__xmod(a, b, c);
  sink(r);
}

int fflow_return_cond__xmod(int v, int w, int c) {
  p('lib/lib/carrier.dart:21:5 fflow_return_cond__xmod');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:29:6 ctxXmodI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__xmod(a, b, c);
  sink(r);
}

int fctrl_1__xmod(int v, int w, int c) {
  p('lib/lib/carrier.dart:39:5 fctrl_1__xmod');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__xmod(a, b, c);
  sink(r);
}

String fflow_return_early_string__xmod(String v, String w, int c) {
  p('lib/lib/carrier.dart:57:8 fflow_return_early_string__xmod');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:65:6 ctxXmodSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__xmod(a, b, c);
  sinkString(r);
}

String fctrl_2__xmod(String v, String w, int c) {
  p('lib/lib/carrier.dart:75:8 fctrl_2__xmod');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:83:6 ctxXmodSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__xmod(a, b, c);
  sinkString(r);
}
