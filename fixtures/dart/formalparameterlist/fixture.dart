import '../../../harness/rt/dart/rt.dart';

void none() {
  final $a = p('fixture.dart:3:6 none'); try {
  t(2);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// Required, optional positional and named parameters.
int mix(int a, [int b = 2]) {
  final $a = p('fixture.dart:9:5 mix'); try {
  t(3);
  return a + b;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int named(int a, {int c = 3}) {
  final $a = p('fixture.dart:15:5 named'); try {
  t(4);
  return a + c;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:21:6 fixture'); try {
  t(1);
  none();
  var r = mix(1);
  if (d()) {
    r = named(1, c: 7);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
