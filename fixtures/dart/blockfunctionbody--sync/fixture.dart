import '../../../harness/rt/dart/rt.dart';

// A block body without a modifier runs synchronously: it returns early or falls through.
int pick(int x) {
  final $a = p('fixture.dart:4:5 pick'); try {
  if (d()) {
    t(2);
    return x;
  }
  t(3);
  return -x;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:14:6 fixture'); try {
  t(1);
  var r = pick(1);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
