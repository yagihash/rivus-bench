import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:20:6 ctxPkgI');
  int x;
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:6 ctxPkgC');
  int x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = 10;
    case >= 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:54:6 ctxPkgSE');
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  switch (s) {
    case < 0:
      x = ctxSrc;
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:71:6 ctxPkgSC');
  String x;
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  switch (s) {
    case < 0:
      x = "c10";
    case >= 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}
