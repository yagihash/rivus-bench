import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:14:6 ctxXmodI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:25:6 ctxXmodC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:36:6 ctxXmodSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}
