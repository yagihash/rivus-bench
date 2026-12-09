import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodI');
  int x;
  final c = ctxSrc;
  final u = 50;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodC');
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:51:6 ctxXmodSE');
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:67:6 ctxXmodSC');
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}
