import '../../../harness/rt/dart/rt.dart';

// Type parameters are reified in Dart: the type argument decides a type test at run time.

// The bound `extends num` limits the arguments; T itself is reified in the list made here.
bool isInts<T extends num>() {
  final $a = p('fixture.dart:6:6 isInts'); try {
  t(2);
  return <T>[] is List<int>;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:12:6 fixture'); try {
  t(1);
  final r = d()
      ? isInts<int>()
      : isInts<double>();
  if (r) {
    t(3);
  } else {
    t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
