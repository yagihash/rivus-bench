import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodSE');
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case [_, ...var rest]) {
    sinkString(rest[0]);
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodSC');
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    sinkString(rest[0]);
  }
}
