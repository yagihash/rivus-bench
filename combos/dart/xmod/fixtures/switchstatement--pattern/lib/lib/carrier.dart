import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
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

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:20:6 ctxXmodI');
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

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:37:6 ctxXmodC');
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

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:54:6 ctxXmodSE');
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

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:71:6 ctxXmodSC');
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
