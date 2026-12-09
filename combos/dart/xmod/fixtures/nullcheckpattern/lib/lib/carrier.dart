import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final int? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:14:6 ctxXmodI');
  final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:25:6 ctxXmodC');
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:36:6 ctxXmodSE');
  final String? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = "c10";
  final u = "c40";
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final String? o = (30 >= 0 && d()) ? "c20" : null;
  var r = "c10";
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}
