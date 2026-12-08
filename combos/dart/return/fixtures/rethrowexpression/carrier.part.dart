part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 30;
  var x = 20;
  try {
    try {
      throw ctxSrc;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:5 ctxFileC');
  final u = 30;
  var x = ctxSrc;
  try {
    try {
      throw 10;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}
