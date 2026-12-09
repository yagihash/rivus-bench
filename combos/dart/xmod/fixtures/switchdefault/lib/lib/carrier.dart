import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:18:6 ctxXmodC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:33:6 ctxXmodSE');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:48:6 ctxXmodSC');
  var x = "";
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}
