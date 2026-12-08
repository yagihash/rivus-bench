part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sink(r);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:17:6 ctxFileI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:31:6 ctxFileC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:45:6 ctxFileSE');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:59:6 ctxFileSC');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}
