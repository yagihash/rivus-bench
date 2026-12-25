import 'bench.dart';
import 'nodes.dart';

class V0 extends Visitor {
  int spare = 0;
  late Visitor next;

  @override
  int visit0(N0 n, int x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 0) {
      return r;
    }
    sink(0, r);
    sink(13, spare);
    return r + source(0);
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

class S_V0 extends S_Visitor {
  String spare = '';
  late S_Visitor next;

  @override
  String visit0(S_N0 n, String x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 0) {
      return r;
    }
    sinkString(0, r);
    sinkString(13, spare);
    return r + sourceString(0);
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

class V1 extends Visitor {
  int spare = 0;
  late Visitor next;

  @override
  int visit0(N0 n, int x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  int visit1(N1 n, int x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 1) {
      return r;
    }
    sink(1, r);
    sink(14, spare);
    return source(1);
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

class S_V1 extends S_Visitor {
  String spare = '';
  late S_Visitor next;

  @override
  String visit0(S_N0 n, String x, int t) {
    return n.child.accept(next, x, t);
  }

  @override
  String visit1(S_N1 n, String x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 1) {
      return r;
    }
    sinkString(1, r);
    sinkString(14, spare);
    return sourceString(1);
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

class V2 extends Visitor {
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
    if (t != 2) {
      return r;
    }
    sink(2, r);
    sink(15, spare);
    return r + source(2);
  }

  @override
  int visit3(N3 n, int x, int t) {
    return n.child.accept(next, x, t);
  }
}

class S_V2 extends S_Visitor {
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
    if (t != 2) {
      return r;
    }
    sinkString(2, r);
    sinkString(15, spare);
    return r + sourceString(2);
  }

  @override
  String visit3(S_N3 n, String x, int t) {
    return n.child.accept(next, x, t);
  }
}

class V3 extends Visitor {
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
    if (t != 3) {
      return r;
    }
    sink(3, r);
    sink(16, spare);
    return r + source(3);
  }
}

class S_V3 extends S_Visitor {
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
    if (t != 3) {
      return r;
    }
    sinkString(3, r);
    sinkString(16, spare);
    return r + sourceString(3);
  }
}

class V4 extends Visitor {
  int spare = 0;
  late Visitor next;

  @override
  int visit0(N0 n, int x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 4) {
      return r;
    }
    sink(4, r);
    sink(17, spare);
    return r + source(4);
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

class S_V4 extends S_Visitor {
  String spare = '';
  late S_Visitor next;

  @override
  String visit0(S_N0 n, String x, int t) {
    final r = n.child.accept(next, x, t);
    if (t != 4) {
      return r;
    }
    sinkString(4, r);
    sinkString(17, spare);
    return r + sourceString(4);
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
