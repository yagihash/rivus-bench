import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  return b;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  return b;
}
