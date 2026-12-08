part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('carrier.part.dart:10:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('carrier.part.dart:26:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:35:6 ctxFileSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('carrier.part.dart:42:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:51:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('carrier.part.dart:58:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}
