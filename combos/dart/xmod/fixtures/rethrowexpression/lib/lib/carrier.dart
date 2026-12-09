import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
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

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodC');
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

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodSE');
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

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:51:6 ctxXmodSC');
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
