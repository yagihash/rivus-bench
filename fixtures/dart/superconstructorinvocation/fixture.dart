import '../../../harness/rt/dart/rt.dart';

// super(...) is the last entry of the initializer list: the entries before it run first, then
// its arguments, then the super constructor, then the body. super(...) calls the unnamed
// constructor of the superclass, super.other(...) a named one.
class Base {
  final int a;
  Base(this.a) {
    final $a = p('fixture.dart:8:3 Base'); try {
    t(4);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Base.other(this.a) {
    final $a = p('fixture.dart:13:8 Base.other'); try {
    t(6);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Derived extends Base {
  final int b;

  Derived(int v)
      : b = m2(),
        super(
            m3() + v) {
    final $a = p('fixture.dart:22:3 Derived'); try {
    t(5);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Derived.other(int v)
      : b = m4(),
        super.other(
            m5() + v) {
    final $a = p('fixture.dart:32:15 Derived.other'); try {
    t(7);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:39:6 fixture'); try {
  t(1);
  var o = Derived(1);
  if (d()) {
    o = Derived.other(2);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:49:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:55:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m4() {
  final $a = p('fixture.dart:61:5 m4'); try {
  t(4);
  return 4;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m5() {
  final $a = p('fixture.dart:67:5 m5'); try {
  t(5);
  return 5;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_super_call_arg_field() {
  final $a = p('fixture.dart:75:6 flow_super_call_arg_field'); try {
  final a = source();
  final u = 20;
  final r = Derived(a).a;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:83:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Derived(a).a;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field': flow_super_call_arg_field, 'ctrl_1': ctrl_1};
