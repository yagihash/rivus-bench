import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  return l.last;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:13:5 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  return l.last;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:5 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  return l.last;
}
