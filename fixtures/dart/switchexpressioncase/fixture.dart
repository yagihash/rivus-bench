import '../../../harness/rt/dart/rt.dart';

int arm(int n) {
  p('fixture.dart:3:5 arm');
  t(n);
  return n;
}

void fixture() {
  p('fixture.dart:9:6 fixture');
  t(1);
  final v = d() ? 1 : (d() ? 2 : 3);
  final r = switch (v) {
    1 => arm(2),
    2 => arm(3),
    _ => arm(4),
  };
  t(r + 10);
  t(9);
}
