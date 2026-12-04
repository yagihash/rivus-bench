import '../../../harness/rt/dart/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class Pt {
  int x = m2();
  final int w;
  int y;

  Pt(int v)
      : w = v,
        y = m3() {
    final $a = p('fixture.dart:11:3 Pt'); try {
    t(4);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Pt.origin()
      : w = 0,
        y = m5() {
    final $a = p('fixture.dart:18:6 Pt.origin'); try {
    t(6);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:26:6 fixture'); try {
  t(1);
  var pt = Pt(1);
  if (d()) {
    pt = Pt.origin();
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:36:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:42:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m5() {
  final $a = p('fixture.dart:48:5 m5'); try {
  t(5);
  return 5;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_generative_arg_field() {
  final $a = p('fixture.dart:56:6 flow_generative_arg_field'); try {
  final a = source();
  final u = 20;
  final r = Pt(a).w;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:64:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Pt(a).w;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field': flow_generative_arg_field, 'ctrl_1': ctrl_1};
