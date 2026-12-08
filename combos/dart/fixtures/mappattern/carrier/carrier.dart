import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    sink(v);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    sink(v);
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgSE');
  final m = {1: "c10", 2: ctxSrc};
  final u = "c30";
  if (m case {2: var v}) {
    sinkString(v);
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSC');
  final m = {1: "c10", 2: "c20"};
  final u = ctxSrc;
  if (m case {2: var v}) {
    sinkString(v);
  }
}
