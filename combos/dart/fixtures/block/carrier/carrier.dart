import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}
