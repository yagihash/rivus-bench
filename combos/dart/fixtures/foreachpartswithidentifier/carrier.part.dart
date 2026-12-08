part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [ctxSrc, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:6 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:6 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:42:6 ctxFileSE');
  final c = 30;
  final u = "c40";
  var e = "";
  for (e in [ctxSrc, "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:55:6 ctxFileSC');
  final c = 30;
  final u = ctxSrc;
  var e = "";
  for (e in ["c10", "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}
