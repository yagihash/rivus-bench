import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:23:6 ctxPkgSE');
  var x = ctxSrc;
  {
    final x = "c20";
    final y = x;
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:33:6 ctxPkgSC');
  var x = "c10";
  {
    final x = ctxSrc;
    final y = x;
  }
  sinkString(x);
}
