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
  // A constant object is made at compile time: no constructor runs for it.
  final k = d()
      ? const Cst(1)
      : const Cst(2);
  var s = k.twice;
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_const_arg() {
  final $a = p('fixture.dart:42:6 flow_const_arg'); try {
  final a = source();
  final u = 20;
  final r = const Cst(7).n + a;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:50:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final r = const Cst(7).n + a;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg': flow_const_arg, 'ctrl_1': ctrl_1};
