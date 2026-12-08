import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = 30;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:57:6 ctxPkgSE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = ctxSrc;
    }
    x = "c30";
  }
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:75:6 ctxPkgSC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = "c20";
    }
    x = "c30";
  }
  sinkString(x);
}
