import '../../../harness/rt/dart/rt.dart';

class Base {
  int v = 1;

  Base() {
    final $a = p('fixture.dart:6:3 Base'); try {
    t(2);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int m() {
    final $a = p('fixture.dart:11:7 Base.m'); try {
    t(3);
    return v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int get g {
    final $a = p('fixture.dart:17:11 Base.g'); try {
    t(4);
    return v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Sub extends Base {
  int w = 2;

  Sub() {
    final $a = p('fixture.dart:27:3 Sub'); try {
    t(5);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  @override
  int m() {
    final $a = p('fixture.dart:33:7 Sub.m'); try {
    t(6);
    return super.m() + super.g;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:40:6 fixture'); try {
  t(1);
  final s = Sub();
  if (d()) {
    s.m();
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg {
  int pass(int x) {
    final $a = p('fixture.dart:53:7 Upflow_super_method_arg.pass'); try {
    return x;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}
class Downflow_super_method_arg extends Upflow_super_method_arg {
  @override
  int pass(int x) {
    final $a = p('fixture.dart:60:7 Downflow_super_method_arg.pass'); try {
    return super.pass(x);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void flow_super_method_arg() {
  final $a = p('fixture.dart:66:6 flow_super_method_arg'); try {
  final a = source();
  final u = 20;
  final o = Downflow_super_method_arg();
  final r = o.pass(a);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

class Upctrl_1 {
  int pass(int x) {
    final $a = p('fixture.dart:76:7 Upctrl_1.pass'); try {
    return x;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}
class Downctrl_1 extends Upctrl_1 {
  @override
  int pass(int x) {
    final $a = p('fixture.dart:83:7 Downctrl_1.pass'); try {
    return super.pass(x);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void ctrl_1() {
  final $a = p('fixture.dart:89:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final o = Downctrl_1();
  final r = o.pass(a);
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg': flow_super_method_arg, 'ctrl_1': ctrl_1};
