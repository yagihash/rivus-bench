import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:13:5 ctxPkgC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return x;
}
