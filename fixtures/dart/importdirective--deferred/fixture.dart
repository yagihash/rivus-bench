
import 'dart:math' deferred as lib;
import '../../../harness/rt/dart/rt.dart';

// A deferred library is loaded by lib.loadLibrary(); its names are usable only after that.
Future<void> fixture() async {
  final $a = p('fixture.dart:6:14 fixture'); try {
  t(1);
  if (d()) {
    await lib.loadLibrary();
    t(2);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
