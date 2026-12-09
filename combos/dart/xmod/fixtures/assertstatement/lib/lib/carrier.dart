import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:16:6 ctxXmodI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:29:6 ctxXmodC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:42:6 ctxXmodSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:55:6 ctxXmodSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), "c20");
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sinkString(x);
}
