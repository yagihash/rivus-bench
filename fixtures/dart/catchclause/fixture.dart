import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // Clauses are tried in order: the first whose type matches takes the error.
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    if (d()) {
      throw 'a';
    }
    t(3);
  } on num catch (e) {
    t(4);
  } on int catch (e) {
    t(5);
  } catch (e) {
    t(6);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
