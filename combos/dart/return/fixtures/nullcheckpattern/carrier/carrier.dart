import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final int? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  return r;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:14:5 ctxPkgI');
  final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  return r;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:25:5 ctxPkgC');
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  return r;
}
