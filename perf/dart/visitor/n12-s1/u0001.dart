import 'bench.dart';
import 'nodes.dart';

class V5 extends Visitor {
  int spare = 0;
  late Visitor next;

  @override
  int visit0(N0 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit1(N1 n, int x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 5) {
      return r;
    }
    sink(5, r);
    sink(18, spare);
    return r + source(5);
  }

  @override
  int visit2(N2 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit3(N3 n, int x, int t) {
    return n.child.accept(next, x, t);
  }
}

class S_V5 extends S_Visitor {
  String spare = '';
  late S_Visitor next;

  @override
  String visit0(S_N0 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit1(S_N1 n, String x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 5) {
      return r;
    }
    sinkString(5, r);
    sinkString(18, spare);
    return r + sourceString(5);
  }

  @override
  String visit2(S_N2 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit3(S_N3 n, String x, int t) {
    return n.child.accept(next, x, t);
  }
}

class V6 extends Visitor {
  int spare = 0;
  late Visitor next;

  @override
  int visit0(N0 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit1(N1 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit2(N2 n, int x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 6) {
      return r;
    }
    sink(6, r);
    sink(19, spare);
    return source(6);
  }

  @override
  int visit3(N3 n, int x, int t) {
    return n.child.accept(next, x, t);
  }
}

class S_V6 extends S_Visitor {
  String spare = '';
  late S_Visitor next;

  @override
  String visit0(S_N0 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit1(S_N1 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit2(S_N2 n, String x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 6) {
      return r;
    }
    sinkString(6, r);
    sinkString(19, spare);
    return sourceString(6);
  }

  @override
  String visit3(S_N3 n, String x, int t) {
    return n.child.accept(next, x, t);
  }
}

class V7 extends Visitor {
  int spare = 0;
  late Visitor next;

  @override
  int visit0(N0 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit1(N1 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit2(N2 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit3(N3 n, int x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 7) {
      return r;
    }
    sink(7, r);
    sink(20, spare);
    return r + source(7);
  }
}

class S_V7 extends S_Visitor {
  String spare = '';
  late S_Visitor next;

  @override
  String visit0(S_N0 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit1(S_N1 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit2(S_N2 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit3(S_N3 n, String x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 7) {
      return r;
    }
    sinkString(7, r);
    sinkString(20, spare);
    return r + sourceString(7);
  }
}

class V8 extends Visitor {
  int spare = 0;
  late Visitor next;

  @override
  int visit0(N0 n, int x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 8) {
      return r;
    }
    sink(8, r);
    sink(21, spare);
    return r + source(8);
  }

  @override
  int visit1(N1 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit2(N2 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit3(N3 n, int x, int t) {
    return n.child.accept(next, x, t);
  }
}

class S_V8 extends S_Visitor {
  String spare = '';
  late S_Visitor next;

  @override
  String visit0(S_N0 n, String x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 8) {
      return r;
    }
    sinkString(8, r);
    sinkString(21, spare);
    return r + sourceString(8);
  }

  @override
  String visit1(S_N1 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit2(S_N2 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit3(S_N3 n, String x, int t) {
    return n.child.accept(next, x, t);
  }
}

class V9 extends Visitor {
  int spare = 0;
  late Visitor next;

  @override
  int visit0(N0 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit1(N1 n, int x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 9) {
      return r;
    }
    sink(9, r);
    sink(22, spare);
    return r + source(9);
  }

  @override
  int visit2(N2 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit3(N3 n, int x, int t) {
    return n.child.accept(next, x, t);
  }
}

class S_V9 extends S_Visitor {
  String spare = '';
  late S_Visitor next;

  @override
  String visit0(S_N0 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit1(S_N1 n, String x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 9) {
      return r;
    }
    sinkString(9, r);
    sinkString(22, spare);
    return r + sourceString(9);
  }

  @override
  String visit2(S_N2 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit3(S_N3 n, String x, int t) {
    return n.child.accept(next, x, t);
  }
}
