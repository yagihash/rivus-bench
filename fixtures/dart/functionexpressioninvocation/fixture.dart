import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // A closure called at once, and one called through a variable.
  (() => px(p('fixture.dart:7:4 func-lit'), () => 1))();
  var f = (int x) {
    final $a = p('fixture.dart:8:11 func-lit'); try {
    t(2);
    return x + 1;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } };
  var r = f(1);
  if (d()) {
    r = f(2);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
