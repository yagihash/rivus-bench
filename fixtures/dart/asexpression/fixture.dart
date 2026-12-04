import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A failed cast throws.
  final Object o = d() ? 1 : 'a';
  try {
    final n = o as int;
    t(2);
  } catch (e) {
    t(3);
  }
  t(9);
}
