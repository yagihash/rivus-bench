import '../../../harness/rt/dart/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class Base {
  final int a;
  final int b;
  Base(this.a, this.b) {
    final $a = p('fixture.dart:9:3 Base'); try {
    t(3);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Derived extends Base {
  Derived(super.a, super.b) {
    final $a = p('fixture.dart:16:3 Derived'); try {
    t(4);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:22:6 fixture'); try {
  t(1);
  final a = m2();
  var o = Derived(a, 1);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:30:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_super_arg_field() {
  final $a = p('fixture.dart:38:6 flow_super_arg_field'); try {
  final a = source();
  final u = 20;
  final r = Derived(a, 1).a;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:46:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Derived(a, 1).a;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field': flow_super_arg_field, 'ctrl_1': ctrl_1};
