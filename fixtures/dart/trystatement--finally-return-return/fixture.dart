import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A return in finally replaces the value of an earlier return.
  final r = g();
  t(r);
  t(9);
}

int g() {
  p('fixture.dart:12:5 g');
  try {
    t(2);
    if (d()) {
      return 3;
    }
    t(4);
  } finally {
    t(5);
    if (d()) {
      // ignore: control_flow_in_finally
      return 6;
    }
    t(7);
  }
  return 8;
}
