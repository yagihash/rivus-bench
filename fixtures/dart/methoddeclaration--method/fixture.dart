import '../../../harness/rt/dart/rt.dart';

class Box {
  int _n = 0;

  int bump(int by) {
    final $a = p('fixture.dart:6:7 Box.bump'); try {
    t(2);
    return _n += by;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int twice() => px(p('fixture.dart:12:7 Box.twice'), () => _n * 2);

  static int make() {
    final $a = p('fixture.dart:14:14 Box.make'); try {
    t(3);
    return 1;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:21:6 fixture'); try {
  t(1);
  final b = Box();
  final x = b.bump(1);
  if (d()) {
    b.twice();
  }
  final y = Box.make();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
