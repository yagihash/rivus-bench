import '../../../harness/rt/dart/rt.dart';

int twice(int x) => px(p('fixture.dart:3:5 twice'), () => x * 2);

int sign(int x) => px(p('fixture.dart:5:5 sign'), () => x > 0 ? 1 : -1);

class Box {
  int v = 1;

  int plus(int by) => px(p('fixture.dart:10:7 Box.plus'), () => v + by);
}

void fixture() {
  final $a = p('fixture.dart:13:6 fixture'); try {
  t(1);
  var a = twice(2);
  if (d()) {
    a = sign(a);
  } else {
    var b = Box();
    a = b.plus(a);
  }
  // A closure with an expression body.
  var f = (int x) => px(p('fixture.dart:24:11 func-lit'), () => x + 1);
  a = f(a);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
