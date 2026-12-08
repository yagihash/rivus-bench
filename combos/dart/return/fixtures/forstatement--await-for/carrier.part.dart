part of 'fixture.dart';

Future<int> ctxFileE(int ctxSrc) async {
  p('carrier.part.dart:3:13 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__file(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<int> ctxFileI(int ctxSrc) async {
  p('carrier.part.dart:19:13 ctxFileI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__file(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<int> ctxFileC(int ctxSrc) async {
  p('carrier.part.dart:35:13 ctxFileC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__file(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}
