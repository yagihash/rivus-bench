import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = ctxSrc, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodI');
  var x = 30;
  final c = ctxSrc;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodC');
  var x = 30;
  final c = 40;
  final u = ctxSrc;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodSE');
  var x = "c30";
  final c = 40;
  final u = "c50";
  for (var i = ctxSrc, j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:51:6 ctxXmodSC');
  var x = "c30";
  final c = 40;
  final u = ctxSrc;
  for (var i = "c10", j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}
