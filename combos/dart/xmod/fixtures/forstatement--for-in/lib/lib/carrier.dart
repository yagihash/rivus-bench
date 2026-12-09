import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final c = 30;
  final u = 40;
  var x = 0;
  for (final e in [ctxSrc, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodI');
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:45:6 ctxXmodSE');
  final c = 30;
  final u = "c40";
  var x = "";
  for (final e in [ctxSrc, "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  final c = 30;
  final u = ctxSrc;
  var x = "";
  for (final e in ["c10", "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}
