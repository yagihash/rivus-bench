import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final l = [(10, ctxSrc)];
  final u = 30;
  for (var (a, b) in l) {
    sink(b);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final l = [(10, 20)];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sink(b);
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgSE');
  final l = [("c10", ctxSrc)];
  final u = "c30";
  for (var (a, b) in l) {
    sinkString(b);
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSC');
  final l = [("c10", "c20")];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sinkString(b);
  }
}
