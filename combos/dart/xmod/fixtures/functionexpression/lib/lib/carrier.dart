import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('lib/lib/carrier.dart:10:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:19:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('lib/lib/carrier.dart:26:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('lib/lib/carrier.dart:42:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:51:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('lib/lib/carrier.dart:58:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}
