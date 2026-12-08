import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  sink(l.last);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgSE');
  final c = 30;
  final u = "c40";
  final l = ["c10", if (c >= 0 && d()) ctxSrc];
  sinkString(l.last);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgSC');
  final c = 30;
  final u = ctxSrc;
  final l = ["c10", if (c >= 0 && d()) "c20"];
  sinkString(l.last);
}
