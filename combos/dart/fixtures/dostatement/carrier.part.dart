part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? ctxSrc : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:6 ctxFileI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:6 ctxFileC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}
