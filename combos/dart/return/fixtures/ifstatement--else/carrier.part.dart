part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  int x;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:5 ctxFileI');
  int x;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:5 ctxFileC');
  int x;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  return x;
}
