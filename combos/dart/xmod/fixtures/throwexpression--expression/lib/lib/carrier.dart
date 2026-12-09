import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:16:6 ctxXmodC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:29:6 ctxXmodSE');
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:42:6 ctxXmodSC');
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}
