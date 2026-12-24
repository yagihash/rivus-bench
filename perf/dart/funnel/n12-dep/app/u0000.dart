import 'package:funnellib/funnellib.dart';
import 'bench.dart';

int seen = 0;

String s_seen = '';

void site0() {
  final c0 = source(0);
  final c1 = 1;
  final c2 = 1;
  final c3 = 1;
  sink(0, run(() {
    seen = c1;
    seen = c2;
    seen = c3;
    return c0;
  }));
}

void s_site0() {
  final c0 = sourceString(0);
  final c1 = 'a';
  final c2 = 'a';
  final c3 = 'a';
  sinkString(0, s_run(() {
    s_seen = c1;
    s_seen = c2;
    s_seen = c3;
    return c0;
  }));
}

void site1() {
  final c0 = source(2);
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

void s_site1() {
  final c0 = sourceString(2);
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

void site2() {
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

void s_site2() {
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

void site3() {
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

void s_site3() {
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

void site4() {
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

void s_site4() {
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
