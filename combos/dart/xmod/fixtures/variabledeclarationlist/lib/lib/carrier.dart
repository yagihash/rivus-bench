import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodSE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:24:6 ctxXmodSC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}
