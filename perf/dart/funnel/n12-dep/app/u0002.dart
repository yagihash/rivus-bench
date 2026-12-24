import 'package:funnellib/funnellib.dart';
import 'bench.dart';
import 'u0000.dart';

void site10() {
  final c0 = 1;
  final c1 = 1;
  final c2 = 1;
  final c3 = 1;
  run(() {
    seen = c1;
    seen = c2;
    seen = c3;
    return c0;
  });
}

void s_site10() {
  final c0 = 'a';
  final c1 = 'a';
  final c2 = 'a';
  final c3 = 'a';
  s_run(() {
    s_seen = c1;
    s_seen = c2;
    s_seen = c3;
    return c0;
  });
}

void site11() {
  final c0 = source(1);
  final c1 = 1;
  final c2 = 1;
  final c3 = 1;
  sink(1, run(() {
    seen = c1;
    seen = c2;
    seen = c3;
    return c0;
  }));
}

void s_site11() {
  final c0 = sourceString(1);
  final c1 = 'a';
  final c2 = 'a';
  final c3 = 'a';
  sinkString(1, s_run(() {
    s_seen = c1;
    s_seen = c2;
    s_seen = c3;
    return c0;
  }));
}
