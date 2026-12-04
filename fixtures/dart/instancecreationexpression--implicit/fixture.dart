import '../../../harness/rt/dart/rt.dart';

// Objects are made by a creation expression (written with `new`, `const` or neither), whose
// constructor name may carry a selector; a constructor can also be torn off and called later.
class Box {
  final int n;
  Box(this.n) {
    final $a = p('fixture.dart:7:3 Box'); try {
    t(2);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Box.named(this.n) {
    final $a = p('fixture.dart:12:7 Box.named'); try {
    t(3);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Cst {
  final int n;
  const Cst(this.n);

  int get twice {
    final $a = p('fixture.dart:22:11 Cst.twice'); try {
    t(4);
    return n * 2;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:29:6 fixture'); try {
  t(1);
  var a = Box(1);
  if (d()) {
    a = Box.named(2);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_implicit_arg_field() {
  final $a = p('fixture.dart:41:6 flow_implicit_arg_field'); try {
  final a = source();
  final u = 20;
  final r = Box(a).n;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:49:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = Box(a).n;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_arg_field': flow_implicit_arg_field, 'ctrl_1': ctrl_1};
