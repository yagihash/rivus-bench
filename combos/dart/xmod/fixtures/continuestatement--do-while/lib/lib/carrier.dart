import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:51:6 ctxXmodSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:67:6 ctxXmodSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}
