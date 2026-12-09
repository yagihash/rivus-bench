import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodSE');
  final a = ctxSrc;
  var x = "c20";
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:51:6 ctxXmodSC');
  final a = "c10";
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}
