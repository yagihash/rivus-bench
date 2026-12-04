import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  // The type argument is reified: the list is a List<int> and not a List<String>.
  final Object o = <int>[m2()];
  if (o is List<int>) {
    t(3);
  } else {
    t(4);
  }
  if (o is List<String>) {
    t(5);
  } else {
    t(6);
  }
  t(9);
}

int m2() {
  p('fixture.dart:23:5 m2');
  t(2);
  return 2;
}
