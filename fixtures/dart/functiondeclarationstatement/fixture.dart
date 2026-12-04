import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  var base = 10;
  // A local function sees the variables around it.
  int plus(int a) {
    final $a = p('fixture.dart:8:7 plus'); try {
    t(2);
    return a + base;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  var r = plus(1);
  if (d()) {
    base = 20;
    r = plus(2);
  }
  // A local function can call itself.
  int down(int n) {
    final $a = p('fixture.dart:19:7 down'); try {
    if (n > 0) {
      t(3);
      return down(n - 1);
    }
    return 0;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
  r = down(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
