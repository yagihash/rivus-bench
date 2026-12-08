part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  int x;
  final s = 30;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:17:5 ctxFileI');
  int x;
  final s = ctxSrc;
  final u = 40;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:31:5 ctxFileC');
  int x;
  final s = 30;
  final u = ctxSrc;
  final v = d() ? s : 0;
  if (v case > 0) {
    x = 10;
  } else {
    x = 20;
  }
  return x;
}
