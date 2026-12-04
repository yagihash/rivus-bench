import '../../../harness/rt/dart/rt.dart';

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
  // .std is the static getter Cfg.std; .high is an enum value, read without a call.
  final Cfg a = d() ? .std : Cfg(1);
  pick(.high);
  pick(.low);
  t(9);
}
