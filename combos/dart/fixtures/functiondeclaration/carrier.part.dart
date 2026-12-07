part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  int pass(int v) {
    p('carrier.part.dart:5:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:15:6 ctxFileC');
  int pass(int v) {
    p('carrier.part.dart:17:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}
