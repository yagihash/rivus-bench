part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = area2flow_named_h__file(h: a, w: b);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = area2ctrl_1__file(h: a, w: b);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = area2flow_named_h_string__file(h: a, w: b);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = area2ctrl_2__file(h: a, w: b);
  sinkString(r);
}
