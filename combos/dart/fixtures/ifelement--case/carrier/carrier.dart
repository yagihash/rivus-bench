import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:6 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:33:6 ctxPkgSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:43:6 ctxPkgSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}
