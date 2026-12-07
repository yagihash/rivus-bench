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
