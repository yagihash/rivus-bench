import '../../../harness/rt/dart/rt.dart';

// Type parameters are reified in Dart: the type argument decides a type test at run time.

class Box<T> {
  final T v;

  Box(this.v) {
    p('fixture.dart:8:3 Box');
    t(2);
  }

  bool holds(Object o) {
    p('fixture.dart:13:8 Box.holds');
    return o is T;
  }
}

void fixture() {
  p('fixture.dart:19:6 fixture');
  t(1);
  final Object o = d() ? 1 : 'a';
  final b = Box<int>(1);
  if (b.holds(o)) {
    t(3);
  } else {
    t(4);
  }
  t(9);
}
