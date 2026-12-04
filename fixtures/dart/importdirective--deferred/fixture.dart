import 'dart:math' deferred as lib;
import '../../../harness/rt/dart/rt.dart';

// A deferred library is loaded by lib.loadLibrary(); its names are usable only after that.
Future<void> fixture() async {
  p('fixture.dart:5:14 fixture');
  t(1);
  if (d()) {
    await lib.loadLibrary();
    t(2);
    t(1 + lib.max(1, 2));
  }
  t(9);
}
