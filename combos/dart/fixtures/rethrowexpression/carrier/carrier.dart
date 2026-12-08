import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  var x = 20;
  try {
    try {
      throw ctxSrc;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgC');
  final u = 30;
  var x = ctxSrc;
  try {
    try {
      throw 10;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgSE');
  final u = "c30";
  var x = "c20";
  try {
    try {
      throw ctxSrc;
    } catch (e) {
      rethrow;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:51:6 ctxPkgSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    try {
      throw "c10";
    } catch (e) {
      rethrow;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}
