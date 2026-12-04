import '../../../harness/rt/dart/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class K {
  final int a;
  final int b;
  const K(this.a) : b = 2;

  int get sum {
    final $a = p('fixture.dart:11:11 K.sum'); try {
    t(3);
    return a + b;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:18:6 fixture'); try {
  t(1);
  // A constant object is built at compile time: no constructor runs for it.
  final a = m2();
  final k = d()
      ? const K(1)
      : K(a);
  var s = k.sum;
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:30:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_const_arg_getter() {
  final $a = p('fixture.dart:38:6 flow_const_arg_getter'); try {
  final a = source();
  final u = 20;
  final r = K(a).sum;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:46:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = K(a).sum;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter': flow_const_arg_getter, 'ctrl_1': ctrl_1};
