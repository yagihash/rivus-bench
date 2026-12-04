import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The length decides: [x, y] needs exactly two elements, the rest element takes any number.
  final l = d() ? [1, 2] : [1, 2, 3];
  if (l case [var x, var y]) {
    t(2);
  } else if (l case [var x, ...var rest]) {
    if (rest.length > 1) {
      t(3);
    }
  }
  t(9);
}
