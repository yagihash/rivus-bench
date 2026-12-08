import 'package:rivus_bench_rt/rt.dart';

int sum2flow_first__pkg(int a, int b) {
  p('carrier/carrier.dart:3:5 sum2flow_first__pkg');
  return a + b;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__pkg(a, b);
  sink(r);
}

int sum2ctrl_1__pkg(int a, int b) {
  p('carrier/carrier.dart:17:5 sum2ctrl_1__pkg');
  return a + b;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__pkg(a, b);
  sink(r);
}

String sum2flow_first_string__pkg(String a, String b) {
  p('carrier/carrier.dart:31:8 sum2flow_first_string__pkg');
  return a + b;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:36:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__pkg(a, b);
  sinkString(r);
}

String sum2ctrl_2__pkg(String a, String b) {
  p('carrier/carrier.dart:45:8 sum2ctrl_2__pkg');
  return a + b;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:50:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__pkg(a, b);
  sinkString(r);
}
