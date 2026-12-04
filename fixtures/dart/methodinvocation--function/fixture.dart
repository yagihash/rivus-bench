import '../../../harness/rt/dart/rt.dart';

// A call by name, with and without type arguments.
T first<T>(T a, T b) {
  p('fixture.dart:4:3 first');
  t(2);
  return a;
}

void fixture() {
  p('fixture.dart:10:6 fixture');
  t(1);
  var a = first<int>(1, 2);
  if (d()) {
    var b = first('a', 'b');
  }
  t(9);
}
