import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  int x;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:16:6 ctxXmodI');
  int x;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:29:6 ctxXmodC');
  int x;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:42:6 ctxXmodSE');
  String x;
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else {
    x = "c20";
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:55:6 ctxXmodSC');
  String x;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}
