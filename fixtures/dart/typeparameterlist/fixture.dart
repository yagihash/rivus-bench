import '../../../harness/rt/dart/rt.dart';

// Type parameters are reified in Dart: the type argument decides a type test at run time.

// Two type parameters: the list of arguments decides which one the test uses.
bool second<T, U>(Object o) {
  p('fixture.dart:6:6 second');
  return o is U;
}

void fixture() {
  p('fixture.dart:11:6 fixture');
  t(1);
  final Object o = d() ? 1 : 'a';
  if (second<int, String>(o)) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}
