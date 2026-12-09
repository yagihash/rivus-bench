import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  final a = ctxSrc;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:14:6 ctxXmodI');
  final u = 30;
  final a = 10;
  final k = ctxSrc;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:25:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final k = 20;
  final l = [0, -5];
  l[k & 1] = a;
  final r = l[0];
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:36:6 ctxXmodSE');
  final u = "c30";
  final a = ctxSrc;
  final k = 20;
  final l = ["", "mark"];
  l[k & 1] = a;
  final r = l[0];
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final k = 20;
  final l = ["", "mark"];
  l[k & 1] = a;
  final r = l[0];
  sinkString(r);
}
