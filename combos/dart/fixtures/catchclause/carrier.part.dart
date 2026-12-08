part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:43:6 ctxFileC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:63:6 ctxFileSE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:83:6 ctxFileSC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c30";
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}
