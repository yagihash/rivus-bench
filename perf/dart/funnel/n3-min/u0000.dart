import 'funnellib.dart';
import 'bench.dart';

int seen = 0;

String s_seen = '';

void site0() {
  final c0 = source(0);
  sink(0, run(() {
    return c0;
  }));
}

void s_site0() {
  final c0 = sourceString(0);
  sinkString(0, s_run(() {
    return c0;
  }));
}

void site1() {
  final c0 = source(2);
  run(() {
    return c0;
  });
}

void s_site1() {
  final c0 = sourceString(2);
  s_run(() {
    return c0;
  });
}

void site2() {
  final c0 = source(1);
  sink(1, run(() {
    return c0;
  }));
}

void s_site2() {
  final c0 = sourceString(1);
  sinkString(1, s_run(() {
    return c0;
  }));
}
