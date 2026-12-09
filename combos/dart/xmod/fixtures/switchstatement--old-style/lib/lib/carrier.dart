import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodI');
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodC');
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodSE');
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:83:6 ctxXmodSC');
  var x = "";
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}
