part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:17:6 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:31:6 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:45:6 ctxFileSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:59:6 ctxFileSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  }
  sinkString(x);
}
