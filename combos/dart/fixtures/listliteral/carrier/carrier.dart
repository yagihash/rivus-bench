import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final l = [a, b];
  sink(l[0] + l[1]);
}
