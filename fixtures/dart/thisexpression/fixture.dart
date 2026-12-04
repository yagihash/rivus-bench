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
    this.w = 3;
    return this.other() + w;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int other() {
    final $a = p('fixture.dart:40:7 Sub.other'); try {
    t(7);
    return this.w;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Sub self() {
    final $a = p('fixture.dart:46:7 Sub.self'); try {
    t(8);
    return this;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:53:6 fixture'); try {
  t(1);
  final s = Sub();
  if (d()) {
    s.m();
  }
  final r = s.self();
  r.other();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain {
  int v = 0;
  Cellflow_this_field_chain put(int x) {
    final $a = p('fixture.dart:69:29 Cellflow_this_field_chain.put'); try {
    this.v = x;
    return this;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void flow_this_field_chain() {
  final $a = p('fixture.dart:76:6 flow_this_field_chain'); try {
  final a = source();
  final u = 20;
  final c = Cellflow_this_field_chain();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

class Cellctrl_1 {
  int v = 0;
  Cellctrl_1 put(int x) {
    final $a = p('fixture.dart:88:14 Cellctrl_1.put'); try {
    this.v = x;
    return this;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void ctrl_1() {
  final $a = p('fixture.dart:95:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final c = Cellctrl_1();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain': flow_this_field_chain, 'ctrl_1': ctrl_1};
