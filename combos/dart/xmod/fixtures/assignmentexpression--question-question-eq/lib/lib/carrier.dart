import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final c = 30;
  final u = 40;
  int? x = c >= 0 && d() ? ctxSrc : null;
  x ??= 20;
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodI');
  final c = ctxSrc;
  final u = 40;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final c = 30;
  final u = ctxSrc;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodSE');
  final c = 30;
  final u = "c40";
  String? x = c >= 0 && d() ? ctxSrc : null;
  x ??= "c20";
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodSC');
  final c = 30;
  final u = ctxSrc;
  String? x = c >= 0 && d() ? "c10" : null;
  x ??= "c20";
  sinkString(x);
}
