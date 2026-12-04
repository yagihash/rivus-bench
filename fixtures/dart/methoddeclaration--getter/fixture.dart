import '../../../harness/rt/dart/rt.dart';

class Box {
  int _n = 0;

  int get n {
    final $a = p('fixture.dart:6:11 Box.n'); try {
    t(2);
    return _n;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int get twice => px(p('fixture.dart:12:11 Box.twice'), () => _n * 2);

  @override
  String toString() {
    final $a = p('fixture.dart:15:10 Box.toString'); try {
    t(3);
    return 'box';
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:22:6 fixture'); try {
  t(1);
  final b = Box();
  final x = b.n;
  if (d()) {
    final y = b.twice;
  }
  final s = 'is $b';
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
