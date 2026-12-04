import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  var count = 0;
  var inc = () {
    final $a = p('fixture.dart:7:13 func-lit'); try {
    count++;
    t(2);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } };
  inc();
  if (d()) {
    inc();
  }
  // Each iteration of the for loop has its own i: a closure called after the loop sees its own.
  var fs = <void Function()>[];
  for (var i = 0; i < 2; i++) {
    fs.add(() {
      final $a = p('fixture.dart:19:12 func-lit'); try {
      if (i > 0) {
        t(3);
      } else {
        t(4);
      }
    } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } });
  }
  for (var f in fs) {
    f();
  }
  // A callback called from the SDK.
  [1, 2].forEach((x) {
    final $a = p('fixture.dart:32:18 func-lit'); try {
    t(5);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } });
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
