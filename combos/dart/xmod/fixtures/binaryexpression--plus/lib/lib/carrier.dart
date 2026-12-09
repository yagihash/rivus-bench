import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodC');
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodSE');
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:24:6 ctxXmodSC');
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}
