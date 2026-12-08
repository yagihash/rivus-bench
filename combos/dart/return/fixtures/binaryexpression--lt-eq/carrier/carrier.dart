import 'package:rivus_bench_rt/rt.dart';

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgI');
  final u = 30;
  final r = ctxSrc <= 20;
  return r ? 1 : 0;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:10:5 ctxPkgC');
  final u = ctxSrc;
  final r = 10 <= 20;
  return r ? 1 : 0;
}
