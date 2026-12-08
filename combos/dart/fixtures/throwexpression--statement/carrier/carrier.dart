import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgSE');
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}
