import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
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
  return x;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:23:5 ctxPkgI');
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
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:43:5 ctxPkgC');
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
  return x;
}
