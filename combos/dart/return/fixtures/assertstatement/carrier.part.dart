part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:5 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:5 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  return x;
}
