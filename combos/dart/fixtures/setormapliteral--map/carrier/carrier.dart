import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final m = {k & 1: a, 2: 0};
  sink(m[0] ?? -5);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final m = {k & 1: a, 2: ""};
  sinkString(m[0] ?? "mark");
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final m = {k & 1: a, 2: ""};
  sinkString(m[0] ?? "mark");
}
