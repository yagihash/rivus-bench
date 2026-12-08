part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:6 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:6 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:42:6 ctxFileSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:55:6 ctxFileSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), "c20");
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sinkString(x);
}
