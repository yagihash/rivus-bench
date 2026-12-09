import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:45:6 ctxXmodSE');
  String x;
  final s = 30;
  final u = "c40";
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = "c20";
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  String x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}
