import 'package:rivus_bench_rt/rt.dart';

enum Level { low, high }

class Cfg {
  final int n;

  Cfg(this.n) {
    p('fixture.dart:8:3 Cfg.new');
    t(2);
  }

  Cfg.named(this.n) {
    p('fixture.dart:13:7 Cfg.named');
    t(3);
  }

  static Cfg make(int n) {
    p('fixture.dart:18:14 Cfg.make');
    t(4);
    return Cfg(n);
  }

  static Cfg get std {
    p('fixture.dart:24:18 Cfg.std');
    t(5);
    return Cfg(0);
  }
}

int pick(Level l) {
  p('fixture.dart:31:5 pick');
  if (l == Level.high) {
    t(6);
  } else {
    t(7);
  }
  return 0;
}

void fixture() {
  p('fixture.dart:41:6 fixture');
  t(1);
  // The type of the context gives the class: .make() is Cfg.make().
  final Cfg a = .make(1);
  if (d()) {
    final Cfg b = .make(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dsh {
  final int n;
  Dsh(this.n);
  static Dsh make(int n) {
    p('fixture.dart:57:14 Dsh.make');
    final r = Dsh(n);
    return r;
  }
}

void flow_static_call() {
  p('fixture.dart:64:6 flow_static_call');
  final a = source();
  final u = 20;
  final Dsh b = .make(a);
  sink(b.n);
}

void ctrl_1() {
  p('fixture.dart:72:6 ctrl_1');
  final a = 10;
  final u = source();
  final Dsh b = .make(a);
  sink(b.n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_static_call': flow_static_call, 'ctrl_1': ctrl_1};
