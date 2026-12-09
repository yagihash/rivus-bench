import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:20:6 ctxXmodI');
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:37:6 ctxXmodC');
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:54:6 ctxXmodSE');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:71:6 ctxXmodSC');
  var x = "";
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}
