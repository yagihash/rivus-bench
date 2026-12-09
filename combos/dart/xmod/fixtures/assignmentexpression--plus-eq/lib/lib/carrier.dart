import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  var x = ctxSrc;
  x += 20;
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodC');
  final u = ctxSrc;
  var x = 10;
  x += 20;
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodSE');
  final u = "c30";
  var x = ctxSrc;
  x += "c20";
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodSC');
  final u = ctxSrc;
  var x = "c10";
  x += "c20";
  sinkString(x);
}
