import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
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

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgI');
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

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgC');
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

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:51:6 ctxPkgSE');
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

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:67:6 ctxPkgSC');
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
