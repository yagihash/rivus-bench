part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  return x;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:5 ctxFileI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:5 ctxFileC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  return x;
}
