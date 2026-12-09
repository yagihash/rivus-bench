import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:13:6 ctxXmodI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = [0, if (o case int v when v != 0) v];
  sink(l.last);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:33:6 ctxXmodSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final Object o = c >= 0 && d() ? a : 1.5;
  final l = ["", if (o case String v when v != "") v];
  sinkString(l.last);
}
