import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:18:6 ctxPkgI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:33:6 ctxPkgC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}
