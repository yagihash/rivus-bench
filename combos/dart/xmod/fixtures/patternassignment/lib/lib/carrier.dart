import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var a = 10;
  var b = ctxSrc;
  final u = 30;
  (a, b) = (b, a);
  sink(a);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodC');
  var a = 10;
  var b = 20;
  final u = ctxSrc;
  (a, b) = (b, a);
  sink(a);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodSE');
  var a = "c10";
  var b = ctxSrc;
  final u = "c30";
  (a, b) = (b, a);
  sinkString(a);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodSC');
  var a = "c10";
  var b = "c20";
  final u = ctxSrc;
  (a, b) = (b, a);
  sinkString(a);
}
