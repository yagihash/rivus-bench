part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileI');
  var x = 0;
  final s = ctxSrc & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:43:6 ctxFileC');
  var x = 0;
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:63:6 ctxFileSE');
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = ctxSrc;
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:83:6 ctxFileSC');
  var x = "";
  final s = 40 & 3;
  final u = ctxSrc;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}
