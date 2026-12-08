part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:35:6 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:51:6 ctxFileSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:67:6 ctxFileSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}
