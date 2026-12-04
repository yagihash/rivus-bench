import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // A return in finally ends the function and drops the throw that was on its way.
  try {
    final r = g();
    t(r);
  } catch (e) {
    t(8);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int g() {
  final $a = p('fixture.dart:16:5 g'); try {
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    t(3);
  } finally {
    t(4);
    if (d()) {
      // ignore: control_flow_in_finally
      return 5;
    }
    t(6);
  }
  return 7;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
