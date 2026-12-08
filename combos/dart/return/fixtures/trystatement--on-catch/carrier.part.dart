part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:18:5 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:33:5 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  return x;
}
