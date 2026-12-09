import 'package:rivus_bench_rt/rt.dart';

Future<void> ctxXmodE(int ctxSrc) async {
  p('lib/lib/carrier.dart:3:14 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxXmodC(int ctxSrc) async {
  p('lib/lib/carrier.dart:11:14 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxXmodSE(String ctxSrc) async {
  p('lib/lib/carrier.dart:19:14 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctxXmodSC(String ctxSrc) async {
  p('lib/lib/carrier.dart:27:14 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}
