import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:6 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final src = c >= 0 && d() ? [a] : <int>[];
  final l = [0, for (final x in src) x];
  sink(l.last);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:33:6 ctxPkgSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:43:6 ctxPkgSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final src = c >= 0 && d() ? [a] : <String>[];
  final l = ["", for (final x in src) x];
  sinkString(l.last);
}
