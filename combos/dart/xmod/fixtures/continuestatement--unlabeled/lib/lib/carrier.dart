import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:45:6 ctxXmodSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  }
  sinkString(x);
}
