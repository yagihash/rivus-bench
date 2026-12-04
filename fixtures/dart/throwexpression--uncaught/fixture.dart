import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Nothing catches it: the run ends with a throw (the runtime's zone sees it).
  t(2);
  if (d()) {
    throw 1;
  }
  t(3);
  t(9);
}
