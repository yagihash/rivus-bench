import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final a = [ctxSrc];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodC');
  final a = [10];
  final b = [20];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodSE');
  final a = [ctxSrc];
  final b = ["c20"];
  final u = "c30";
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodSC');
  final a = ["c10"];
  final b = ["c20"];
  final u = ctxSrc;
  final l = [...a, ...?b];
  sinkString(l[0] + l[1]);
}
