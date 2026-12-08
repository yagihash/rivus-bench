part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:20:6 ctxFileI');
  var x = 0;
  final s = ctxSrc;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:37:6 ctxFileC');
  var x = 0;
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:54:6 ctxFileSE');
  var x = "";
  final s = 40;
  final u = "c50";
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = ctxSrc;
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:71:6 ctxFileSC');
  var x = "";
  final s = 40;
  final u = ctxSrc;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = "c10";
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}
