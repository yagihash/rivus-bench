import '../../../harness/rt/dart/rt.dart';

class Box {
  int v = 1;

  // An instance getter wins over an extension member of the same name.
  int get twice {
    final $a = p('fixture.dart:7:11 Box.twice'); try {
    t(2);
    return v * 2;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

extension BoxExt on Box {
  int get twice {
    final $a = p('fixture.dart:15:11 BoxExt.twice'); try {
    t(3);
    return v * 3;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int thrice() {
    final $a = p('fixture.dart:21:7 BoxExt.thrice'); try {
    t(4);
    return v * 3;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int add(int by) {
    final $a = p('fixture.dart:27:7 BoxExt.add'); try {
    return v + by;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int get plusOne => px(p('fixture.dart:32:11 BoxExt.plusOne'), () => v + 1);
}

// An extension type is its representation at run time; its members are chosen by the static type.
extension type Meters(int n) implements int {
  int doubled() {
    final $a = p('fixture.dart:37:7 Meters.doubled'); try {
    t(5);
    return n * 2;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:44:6 fixture'); try {
  t(1);
  final b = Box();
  // The instance twice wins; thrice() and plusOne are found in the extension.
  final x = b.twice;
  final y = d() ? b.thrice() : b.plusOne;
  final w = b.add(2);
  final m = Meters(2);
  final z = m.doubled();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
