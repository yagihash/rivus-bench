import '../../../harness/rt/dart/rt.dart';

class Box {
  int _n = 0;

  Box operator +(Box o) {
    final $a = p('fixture.dart:6:7 Box.+'); try {
    t(2);
    return Box().._n = _n + o._n;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  bool operator ==(Object o) => px(p('fixture.dart:12:8 Box.=='), () => o is Box && o._n == _n);
}

void fixture() {
  final $a = p('fixture.dart:15:6 fixture'); try {
  t(1);
  final b = Box();
  final c = b + Box();
  if (d()) {
    final e = b == c;
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
