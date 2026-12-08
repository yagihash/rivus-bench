import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var x = ctxSrc, y = 20;
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:9:5 ctxPkgC');
  var x = 10, y = ctxSrc;
  return x;
}
