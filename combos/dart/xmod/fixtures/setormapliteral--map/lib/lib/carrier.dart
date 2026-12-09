import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final m = {k & 1: a, 2: ""};
  sinkString(m[0] ?? "mark");
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final m = {k & 1: a, 2: ""};
  sinkString(m[0] ?? "mark");
}
