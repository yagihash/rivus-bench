import 'package:rivus_bench_rt/rt.dart';

int area2flow_named_h__pkg({int w = 0, int h = 0}) {
  p('carrier/carrier.dart:3:5 area2flow_named_h__pkg');
  return h + w;
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__pkg(h: a, w: b);
  return r;
}

int area2ctrl_1__pkg({int w = 0, int h = 0}) {
  p('carrier/carrier.dart:17:5 area2ctrl_1__pkg');
  return h + w;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:5 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__pkg(h: a, w: b);
  return r;
}
