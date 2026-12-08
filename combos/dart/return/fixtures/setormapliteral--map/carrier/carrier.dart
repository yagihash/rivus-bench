import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  return m[0] ?? -5;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:12:5 ctxPkgI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {k & 1: a, 2: 0};
  return m[0] ?? -5;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  return m[0] ?? -5;
}
