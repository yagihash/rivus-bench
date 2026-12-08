import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 30;
  var x = ctxSrc;
  x >>>= (20 & 7);
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgC');
  final u = ctxSrc;
  var x = 10;
  x >>>= (20 & 7);
  return x;
}
