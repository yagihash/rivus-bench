import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgSE');
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case [_, ...var rest]) {
    sinkString(rest[0]);
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSC');
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    sinkString(rest[0]);
  }
}
