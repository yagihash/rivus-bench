import 'package:rivus_bench_rt/rt.dart';

int mixflow_list_positional__xmod(int x, {int q = -5}) {
  p('lib/lib/carrier.dart:3:5 mixflow_list_positional__xmod');
  return x + q;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__xmod(a, q: b);
  sink(r);
}

int mixctrl_1__xmod(int x, {int q = -5}) {
  p('lib/lib/carrier.dart:17:5 mixctrl_1__xmod');
  return x + q;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:22:6 ctxXmodC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__xmod(a, q: b);
  sink(r);
}

String mixflow_list_positional_string__xmod(String x, {String q = "mark"}) {
  p('lib/lib/carrier.dart:31:8 mixflow_list_positional_string__xmod');
  return x + q;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:36:6 ctxXmodSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__xmod(a, q: b);
  sinkString(r);
}

String mixctrl_2__xmod(String x, {String q = "mark"}) {
  p('lib/lib/carrier.dart:45:8 mixctrl_2__xmod');
  return x + q;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:50:6 ctxXmodSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__xmod(a, q: b);
  sinkString(r);
}
