import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  if (d()) {
    t(2);
  } else if (d()) {
    t(3);
  } else {
    t(4);
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_chain_then() {
  final $a = p('fixture.dart:18:6 flow_chain_then'); try {
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = source();
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_chain_elseif() {
  final $a = p('fixture.dart:34:6 flow_chain_elseif'); try {
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = source();
  } else {
    x = 30;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_chain_else() {
  final $a = p('fixture.dart:50:6 flow_chain_else'); try {
  int x;
  final c = 40;
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = source();
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_chain_cond() {
  final $a = p('fixture.dart:66:6 flow_chain_cond'); try {
  int x;
  final c = source();
  final c2 = 50;
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_chain_cond2() {
  final $a = p('fixture.dart:82:6 flow_chain_cond2'); try {
  int x;
  final c = 40;
  final c2 = source();
  final u = 60;
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:98:6 ctrl_1'); try {
  int x;
  final c = 40;
  final c2 = 50;
  final u = source();
  if (c >= 0 && d()) {
    x = 10;
  } else if (c2 >= 0 && d()) {
    x = 20;
  } else {
    x = 30;
  }
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_chain_then': flow_chain_then, 'flow_chain_elseif': flow_chain_elseif, 'flow_chain_else': flow_chain_else, 'flow_chain_cond': flow_chain_cond, 'flow_chain_cond2': flow_chain_cond2, 'ctrl_1': ctrl_1};
