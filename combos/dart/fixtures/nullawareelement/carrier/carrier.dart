import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:6 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}
