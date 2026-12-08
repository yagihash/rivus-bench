part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = ctxSrc;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:18:6 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = 20;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:48:6 ctxFileSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = ctxSrc;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:63:6 ctxFileSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  again:
  {
    if (c >= 0 && d()) {
      break again;
    }
    x = "c20";
  }
  sinkString(x);
}
