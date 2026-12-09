import 'package:rivus_bench_rt/rt.dart';

int sum2flow_first__xmod(int a, int b) {
  p('lib/lib/carrier.dart:3:5 sum2flow_first__xmod');
  return a + b;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = sum2flow_first__xmod(a, b);
  sink(r);
}

int sum2ctrl_1__xmod(int a, int b) {
  p('lib/lib/carrier.dart:17:5 sum2ctrl_1__xmod');
  return a + b;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:22:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = sum2ctrl_1__xmod(a, b);
  sink(r);
}

String sum2flow_first_string__xmod(String a, String b) {
  p('lib/lib/carrier.dart:31:8 sum2flow_first_string__xmod');
  return a + b;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:36:6 ctxXmodSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = sum2flow_first_string__xmod(a, b);
  sinkString(r);
}

String sum2ctrl_2__xmod(String a, String b) {
  p('lib/lib/carrier.dart:45:8 sum2ctrl_2__xmod');
  return a + b;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:50:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = sum2ctrl_2__xmod(a, b);
  sinkString(r);
}
