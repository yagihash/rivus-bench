import 'package:rivus_bench_rt/rt.dart';

Future<void> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:3:14 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:11:14 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}
