import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = ctxSrc, y = 20;
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:9:6 ctxPkgC');
  var x = 10, y = ctxSrc;
  sink(x);
}
