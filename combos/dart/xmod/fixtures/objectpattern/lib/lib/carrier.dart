import 'package:rivus_bench_rt/rt.dart';

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodI');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctxXmodSI(String ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodSI');
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case List(last: var v)) {
    sinkString(v);
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodSC');
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sinkString(v);
  }
}
