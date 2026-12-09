import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:18:6 ctxXmodI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:33:6 ctxXmodC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:48:6 ctxXmodSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}
