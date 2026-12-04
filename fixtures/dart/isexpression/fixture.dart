import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final Object o = d() ? 1 : 'a';
  if (o is int) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}
