import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // `int n` matches only an int, and declares n.
  final Object o = d() ? 1 : 'a';
  if (o case int n) {
    if (n > 0) {
      t(2);
    }
  } else {
    t(3);
  }
  t(9);
}
