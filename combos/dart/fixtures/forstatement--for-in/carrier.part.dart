part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 30;
  final u = 40;
  var x = 0;
  for (final e in [ctxSrc, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:17:6 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:31:6 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:45:6 ctxFileSE');
  final c = 30;
  final u = "c40";
  var x = "";
  for (final e in [ctxSrc, "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:59:6 ctxFileSC');
  final c = 30;
  final u = ctxSrc;
  var x = "";
  for (final e in ["c10", "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}
