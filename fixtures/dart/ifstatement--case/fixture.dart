import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // `case` with a guard; the else branch runs when the pattern or the guard fails.
  final v = d() ? 3 : 0;
  if (v case > 0 when d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}
