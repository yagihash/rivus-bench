import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = ctxSrc, y = 20;
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:9:6 ctxXmodC');
  var x = 10, y = ctxSrc;
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodSE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodSC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}
