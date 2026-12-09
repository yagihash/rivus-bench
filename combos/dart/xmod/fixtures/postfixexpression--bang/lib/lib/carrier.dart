import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 20;
  final int? n = ctxSrc;
  final x = n!;
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodC');
  final u = ctxSrc;
  final int? n = 10;
  final x = n!;
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodSE');
  final u = "c20";
  final String? n = ctxSrc;
  final x = n!;
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodSC');
  final u = ctxSrc;
  final String? n = "c10";
  final x = n!;
  sinkString(x);
}
