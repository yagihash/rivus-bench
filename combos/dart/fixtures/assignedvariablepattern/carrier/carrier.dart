import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  int a = 10;
  int b = ctxSrc;
  final u = 30;
  [a, b] = [b, a];
  sink(a);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  int a = 10;
  int b = 20;
  final u = ctxSrc;
  [a, b] = [b, a];
  sink(a);
}
