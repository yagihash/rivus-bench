import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:17:5 ctxPkgC');
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}
