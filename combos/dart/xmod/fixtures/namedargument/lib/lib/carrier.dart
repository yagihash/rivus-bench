import 'package:rivus_bench_rt/rt.dart';

int area2flow_named_h__xmod({int w = 0, int h = 0}) {
  p('lib/lib/carrier.dart:3:5 area2flow_named_h__xmod');
  return h + w;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__xmod(h: a, w: b);
  sink(r);
}

int area2ctrl_1__xmod({int w = 0, int h = 0}) {
  p('lib/lib/carrier.dart:17:5 area2ctrl_1__xmod');
  return h + w;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:22:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__xmod(h: a, w: b);
  sink(r);
}

String area2flow_named_h_string__xmod({String w = "", String h = ""}) {
  p('lib/lib/carrier.dart:31:8 area2flow_named_h_string__xmod');
  return h + w;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:36:6 ctxXmodSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = area2flow_named_h_string__xmod(h: a, w: b);
  sinkString(r);
}

String area2ctrl_2__xmod({String w = "", String h = ""}) {
  p('lib/lib/carrier.dart:45:8 area2ctrl_2__xmod');
  return h + w;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:50:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2__xmod(h: a, w: b);
  sinkString(r);
}
