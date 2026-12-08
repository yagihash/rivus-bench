import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  int a = 10;
  int b = ctxSrc;
  final u = 30;
  [a, b] = [b, a];
  return a;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:5 ctxPkgC');
  int a = 10;
  int b = 20;
  final u = ctxSrc;
  [a, b] = [b, a];
  return a;
}
