import 'package:rivus_bench_rt/rt.dart';

int growflow_default_kept_arg__pkg(int x, [int y = -5]) {
  p('carrier/carrier.dart:3:5 growflow_default_kept_arg__pkg');
  return x + y;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__pkg(a);
  final r2 = growflow_default_kept_arg__pkg(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growctrl_1__pkg(int x, [int y = -5]) {
  p('carrier/carrier.dart:19:5 growctrl_1__pkg');
  return x + y;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:24:6 ctxPkgC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__pkg(a);
  final r2 = growctrl_1__pkg(-5, b);
  final r = r1 + r2;
  sink(r);
}

String growflow_default_kept_arg_string__pkg(String x, [String y = "mark"]) {
  p('carrier/carrier.dart:35:8 growflow_default_kept_arg_string__pkg');
  return x + y;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:40:6 ctxPkgSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__pkg(a);
  final r2 = growflow_default_kept_arg_string__pkg("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

String growctrl_2__pkg(String x, [String y = "mark"]) {
  p('carrier/carrier.dart:51:8 growctrl_2__pkg');
  return x + y;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:56:6 ctxPkgSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__pkg(a);
  final r2 = growctrl_2__pkg("mark", b);
  final r = r1 + r2;
  sinkString(r);
}
