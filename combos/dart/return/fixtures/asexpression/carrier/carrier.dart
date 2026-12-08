import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgC');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  return x;
}
