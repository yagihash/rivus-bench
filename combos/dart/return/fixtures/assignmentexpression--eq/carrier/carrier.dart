import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:13:5 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  return x;
}
