part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  int x;
  final c = 40;
  final u = 50;
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileI');
  int x;
  final c = ctxSrc;
  final u = 50;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:35:6 ctxFileC');
  int x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:51:6 ctxFileSE');
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = ctxSrc;
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:67:6 ctxFileSC');
  String x;
  final c = 40;
  final u = ctxSrc;
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}
