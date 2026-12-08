part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('carrier.part.dart:8:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:16:6 ctxFileC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('carrier.part.dart:21:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:29:6 ctxFileSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('carrier.part.dart:34:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:42:6 ctxFileSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('carrier.part.dart:47:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}
