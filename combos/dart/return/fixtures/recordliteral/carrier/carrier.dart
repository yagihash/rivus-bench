import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (a, b);
  return r.$1 * 2 + r.$2;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:5 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (a, b);
  return r.$1 * 2 + r.$2;
}
