import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // `final x` declares a variable that is new for each element.
  final fs = <Function>[];
  for (final x in [1, 2]) {
    fs.add(() {
      final $a = p('fixture.dart:9:12 func-lit'); try {
      t(2 + x);
    } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } });
    if (d()) {
      t(5);
    }
  }
  for (final f in fs) {
    f();
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
