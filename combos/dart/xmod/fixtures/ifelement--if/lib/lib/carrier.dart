import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  sink(l.last);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodI');
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodC');
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodSE');
  final c = 30;
  final u = "c40";
  final l = ["c10", if (c >= 0 && d()) ctxSrc];
  sinkString(l.last);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodSC');
  final c = 30;
  final u = ctxSrc;
  final l = ["c10", if (c >= 0 && d()) "c20"];
  sinkString(l.last);
}
