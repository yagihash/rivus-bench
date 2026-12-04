import '../../../harness/rt/dart/rt.dart';

// The unit is the file: its top-level variables are initialized lazily, at the first read.
int g = init();

int init() {
  final $a = p('fixture.dart:6:5 init'); try {
  t(3);
  return 5;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:12:6 fixture'); try {
  t(1);
  t(2);
  final x = g;
  t(4);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
