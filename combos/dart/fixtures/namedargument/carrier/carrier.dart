import 'package:rivus_bench_rt/rt.dart';

int area2flow_named_h__pkg({int w = 0, int h = 0}) {
  p('carrier/carrier.dart:3:5 area2flow_named_h__pkg');
  return h + w;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__pkg(h: a, w: b);
  sink(r);
}

int area2ctrl_1__pkg({int w = 0, int h = 0}) {
  p('carrier/carrier.dart:17:5 area2ctrl_1__pkg');
  return h + w;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__pkg(h: a, w: b);
  sink(r);
}

String area2flow_named_h_string__pkg({String w = "", String h = ""}) {
  p('carrier/carrier.dart:31:8 area2flow_named_h_string__pkg');
  return h + w;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:36:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = area2flow_named_h_string__pkg(h: a, w: b);
  sinkString(r);
}

String area2ctrl_2__pkg({String w = "", String h = ""}) {
  p('carrier/carrier.dart:45:8 area2ctrl_2__pkg');
  return h + w;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:50:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2__pkg(h: a, w: b);
  sinkString(r);
}
