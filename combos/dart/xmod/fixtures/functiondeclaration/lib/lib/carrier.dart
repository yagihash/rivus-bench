import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  int pass(int v) {
    p('lib/lib/carrier.dart:5:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodC');
  int pass(int v) {
    p('lib/lib/carrier.dart:17:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodSE');
  String pass(String v) {
    p('lib/lib/carrier.dart:29:10 pass');
    return v;
  }
  final a = ctxSrc;
  final u = "c20";
  final r = pass(a);
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodSC');
  String pass(String v) {
    p('lib/lib/carrier.dart:41:10 pass');
    return v;
  }
  final a = "c10";
  final u = ctxSrc;
  final r = pass(a);
  sinkString(r);
}
