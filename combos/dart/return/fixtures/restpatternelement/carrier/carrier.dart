import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:14:5 ctxPkgC');
  var ctxRes = 0;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}
