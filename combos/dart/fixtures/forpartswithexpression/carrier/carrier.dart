import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  int n;
  var x = 20;
  final c = 30;
  final u = 40;
  for (n = ctxSrc; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgI');
  int n;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgC');
  int n;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:42:6 ctxPkgSE');
  String n;
  var x = "c20";
  final c = 30;
  final u = "c40";
  for (n = ctxSrc; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:55:6 ctxPkgSC');
  String n;
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  for (n = "c10"; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sinkString(x);
}
