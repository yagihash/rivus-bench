import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:10:5 ctxPkgC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  return x;
}
