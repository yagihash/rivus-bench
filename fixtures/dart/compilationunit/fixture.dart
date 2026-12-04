import '../../../harness/rt/dart/rt.dart';

// The unit is the file: its top-level variables are initialized lazily, at the first read.
int g = init();

int init() {
  p('fixture.dart:6:5 init');
  t(3);
  return 5;
}

void fixture() {
  p('fixture.dart:12:6 fixture');
  t(1);
  t(2);
  final x = g;
  t(4);
  t(9);
}
