import 'package:rivus_bench_rt/rt.dart';

int growflow_default_kept_arg__xmod(int x, [int y = -5]) {
  p('lib/lib/carrier.dart:3:5 growflow_default_kept_arg__xmod');
  return x + y;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__xmod(a);
  final r2 = growflow_default_kept_arg__xmod(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growctrl_1__xmod(int x, [int y = -5]) {
  p('lib/lib/carrier.dart:19:5 growctrl_1__xmod');
  return x + y;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:24:6 ctxXmodC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__xmod(a);
  final r2 = growctrl_1__xmod(-5, b);
  final r = r1 + r2;
  sink(r);
}

String growflow_default_kept_arg_string__xmod(String x, [String y = "mark"]) {
  p('lib/lib/carrier.dart:35:8 growflow_default_kept_arg_string__xmod');
  return x + y;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:40:6 ctxXmodSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__xmod(a);
  final r2 = growflow_default_kept_arg_string__xmod("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

String growctrl_2__xmod(String x, [String y = "mark"]) {
  p('lib/lib/carrier.dart:51:8 growctrl_2__xmod');
  return x + y;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:56:6 ctxXmodSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__xmod(a);
  final r2 = growctrl_2__xmod("mark", b);
  final r = r1 + r2;
  sinkString(r);
}
