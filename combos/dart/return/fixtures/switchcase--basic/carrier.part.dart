part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    case 2:
      x = 20;
      break;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:5 ctxFileC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    case 2:
      x = 20;
      break;
  }
  return x;
}
