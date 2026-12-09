import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:45:6 ctxXmodSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}
