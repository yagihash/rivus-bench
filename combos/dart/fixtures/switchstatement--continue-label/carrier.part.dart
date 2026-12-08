part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 0;
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = ctxSrc;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileI');
  var x = 0;
  final c = ctxSrc;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:43:6 ctxFileC');
  var x = 0;
  final c = 30;
  final u = ctxSrc;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:63:6 ctxFileSE');
  var x = "";
  final c = 30;
  final u = "c40";
  final k = 1;
  switch (k) {
    case 1:
      x = ctxSrc;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = "c20";
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:83:6 ctxFileSC');
  var x = "";
  final c = 30;
  final u = ctxSrc;
  final k = 1;
  switch (k) {
    case 1:
      x = "c10";
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = "c20";
  }
  sinkString(x);
}
