import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {0: a, 1: 0};
  sink(m[k & 1] ?? -5);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final m = {0: a, 1: ""};
  sinkString(m[k & 1] ?? "mark");
}
