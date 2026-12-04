import '../../../harness/rt/dart/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var n = 0;
  while (n < 2 && d()) {
    t(2);
    if (d()) {
      t(3);
      break;
    }
    t(4);
    n++;
  }
  t(9);
}
