import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodSE');
  final r = ("c10", x: ctxSrc);
  final u = "c30";
  var (_, x: b) = r;
  sinkString(b);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodSC');
  final r = ("c10", x: "c20");
  final u = ctxSrc;
  var (_, x: b) = r;
  sinkString(b);
}
