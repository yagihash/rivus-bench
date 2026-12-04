import '../../../harness/rt/dart/rt.dart';

// Type parameters are reified in Dart: the type argument decides a type test at run time.

// Two type parameters: the list of arguments decides which one the test uses.
bool second<T, U>(Object o) {
  final $a = p('fixture.dart:6:6 second'); try {
  return o is U;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:11:6 fixture'); try {
  t(1);
  final Object o = d() ? 1 : 'a';
  if (second<int, String>(o)) {
    t(2);
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
