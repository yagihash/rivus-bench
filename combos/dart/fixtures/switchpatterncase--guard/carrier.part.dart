part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:20:6 ctxFileI');
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:37:6 ctxFileC');
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:54:6 ctxFileSE');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:71:6 ctxFileSC');
  var x = "";
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}
