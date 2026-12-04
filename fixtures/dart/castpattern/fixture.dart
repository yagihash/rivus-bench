import '../../../harness/rt/dart/rt.dart';

// Refutable patterns in switch and if-case. The value comes from d(), so both the
// matching and the failing path run.
class Num {
  final int v;
  const Num(this.v);

  // A relational pattern calls this operator on the value: an implicit call.
  bool operator <(Num o) {
    final $a = p('fixture.dart:10:17 Num.<'); try {
    t(7);
    return v < o.v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  // A constant pattern compares the constant with the value through this operator.
  @override
  bool operator ==(Object o) {
    final $a = p('fixture.dart:18:17 Num.=='); try {
    t(8);
    return o is Num && o.v == v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  @override
  int get hashCode => px(p('fixture.dart:25:11 Num.hashCode'), () => v);
}

void fixture() {
  final $a = p('fixture.dart:28:6 fixture'); try {
  t(1);
  // A failed cast throws, and nothing catches it: the run ends with a throw.
  final Object v = d() ? 5 : 'five';
  if (v case var x as int when d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
