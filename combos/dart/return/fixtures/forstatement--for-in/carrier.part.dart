part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final c = 30;
  final u = 40;
  var x = 0;
  for (final e in [ctxSrc, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:17:5 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:31:5 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}
