import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var ctxRes = 0;
  final Object o = ctxSrc;
  final u = 20;
  if (o case var x as int) {
    ctxRes = x;
  }
  return ctxRes;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:14:5 ctxPkgC');
  var ctxRes = 0;
  final Object o = 10;
  final u = ctxSrc;
  if (o case var x as int) {
    ctxRes = x;
  }
  return ctxRes;
}
