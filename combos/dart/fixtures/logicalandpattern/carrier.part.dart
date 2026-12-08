part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sink(r);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = ctxSrc;
  }
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:47:6 ctxFileSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}
