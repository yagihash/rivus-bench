import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodSE');
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}
