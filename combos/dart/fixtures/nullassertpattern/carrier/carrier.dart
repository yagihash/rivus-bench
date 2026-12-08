import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final int? o = ctxSrc;
  final u = 20;
  if (o case var x!) {
    sink(x);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final int? o = 10;
  final u = ctxSrc;
  if (o case var x!) {
    sink(x);
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgSE');
  final String? o = ctxSrc;
  final u = "c20";
  if (o case var x!) {
    sinkString(x);
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSC');
  final String? o = "c10";
  final u = ctxSrc;
  if (o case var x!) {
    sinkString(x);
  }
}
