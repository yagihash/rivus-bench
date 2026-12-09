import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final s = <String>{a, b};
  sinkString(s.first * 2 + s.last);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final s = <String>{a, b};
  sinkString(s.first * 2 + s.last);
}
