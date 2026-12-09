import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodC');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodSE');
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodSC');
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}
