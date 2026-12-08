import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgSE');
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:42:6 ctxPkgSC');
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}
