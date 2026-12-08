import 'package:rivus_bench_rt/rt.dart';

int mixflow_list_positional__pkg(int x, {int q = -5}) {
  p('carrier/carrier.dart:3:5 mixflow_list_positional__pkg');
  return x + q;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__pkg(a, q: b);
  sink(r);
}

int mixctrl_1__pkg(int x, {int q = -5}) {
  p('carrier/carrier.dart:17:5 mixctrl_1__pkg');
  return x + q;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:6 ctxPkgC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__pkg(a, q: b);
  sink(r);
}

String mixflow_list_positional_string__pkg(String x, {String q = "mark"}) {
  p('carrier/carrier.dart:31:8 mixflow_list_positional_string__pkg');
  return x + q;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:36:6 ctxPkgSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__pkg(a, q: b);
  sinkString(r);
}

String mixctrl_2__pkg(String x, {String q = "mark"}) {
  p('carrier/carrier.dart:45:8 mixctrl_2__pkg');
  return x + q;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:50:6 ctxPkgSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__pkg(a, q: b);
  sinkString(r);
}
