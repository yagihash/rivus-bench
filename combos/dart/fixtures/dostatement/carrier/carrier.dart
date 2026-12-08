import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:42:6 ctxPkgSE');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:55:6 ctxPkgSC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}
