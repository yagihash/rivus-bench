import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:14:6 ctxXmodI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:25:6 ctxXmodC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = 20;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:36:6 ctxXmodSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = ctxSrc;
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2 && c >= 0 && d(); i++) {
    x = "c20";
  }
  sinkString(x);
}
