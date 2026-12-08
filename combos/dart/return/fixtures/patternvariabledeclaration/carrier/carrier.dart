import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final a = 10;
  final b = ctxSrc;
  var (c, e) = (a, b);
  final u = 30;
  return e;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:5 ctxPkgC');
  final a = 10;
  final b = 20;
  var (c, e) = (a, b);
  final u = ctxSrc;
  return e;
}
