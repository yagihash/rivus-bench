part of 'fixture.dart';

Future<void> ctxFileE(int ctxSrc) async {
  p('carrier.part.dart:3:14 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxFileC(int ctxSrc) async {
  p('carrier.part.dart:11:14 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxFileSE(String ctxSrc) async {
  p('carrier.part.dart:19:14 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctxFileSC(String ctxSrc) async {
  p('carrier.part.dart:27:14 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}
