import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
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

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodI');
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

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodC');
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

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodSE');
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

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:83:6 ctxXmodSC');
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
