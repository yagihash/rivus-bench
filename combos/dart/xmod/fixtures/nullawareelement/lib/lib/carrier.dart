import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:13:6 ctxXmodI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final int? n = c >= 0 && d() ? a : null;
  final l = [0, ?n];
  sink(l.last);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:33:6 ctxXmodSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final String? n = c >= 0 && d() ? a : null;
  final l = ["", ?n];
  sinkString(l.last);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final String? n = c >= 0 && d() ? a : null;
  final l = ["", ?n];
  sinkString(l.last);
}
