import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:10:5 ctxPkgC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  return y;
}
