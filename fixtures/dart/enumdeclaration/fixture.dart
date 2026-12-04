import '../../../harness/rt/dart/rt.dart';

// A plain enum: constants only, no members of its own.
enum Color { red, green }

void fixture() {
  final $a = p('fixture.dart:6:6 fixture'); try {
  t(1);
  final c = d() ? Color.red : Color.green;
  if (c == Color.red) {
    t(2);
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
