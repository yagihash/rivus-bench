import '../../../harness/rt/dart/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
abstract class Shape {
  int get n;

  factory Shape(int n) {
    final $a = p('fixture.dart:9:11 Shape'); try {
    t(2);
    if (d()) {
      return Circle(n);
    }
    return Square(n);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Circle implements Shape {
  final int n;
  Circle(this.n) {
    final $a = p('fixture.dart:21:3 Circle'); try {
    t(3);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Square implements Shape {
  final int n;
  Square(this.n) {
    final $a = p('fixture.dart:29:3 Square'); try {
    t(4);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:35:6 fixture'); try {
  t(1);
  var s = Shape(1);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_factory_arg_field() {
  final $a = p('fixture.dart:44:6 flow_factory_arg_field'); try {
  final a = source();
  final u = 20;
  final r = Shape(a).n;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:52:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Shape(a).n;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field': flow_factory_arg_field, 'ctrl_1': ctrl_1};
