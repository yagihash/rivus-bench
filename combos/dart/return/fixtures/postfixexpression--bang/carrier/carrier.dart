import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 20;
  final int? n = ctxSrc;
  final x = n!;
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgC');
  final u = ctxSrc;
  final int? n = 10;
  final x = n!;
  return x;
}
