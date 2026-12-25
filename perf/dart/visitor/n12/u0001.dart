import 'bench.dart';
import 'nodes.dart';

class V5 extends Visitor {
  int spare = 0;

  @override
  int visit0(N0 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit1(N1 n, int x) {
    final r = n.child.accept(this, x);
    sink(5, r);
    sink(18, spare);
    return r + source(5);
  }

  @override
  int visit2(N2 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit3(N3 n, int x) {
    return n.child.accept(this, x);
  }
}

class S_V5 extends S_Visitor {
  String spare = '';

  @override
  String visit0(S_N0 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit1(S_N1 n, String x) {
    final r = n.child.accept(this, x);
    sinkString(5, r);
    sinkString(18, spare);
    return r + sourceString(5);
  }

  @override
  String visit2(S_N2 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit3(S_N3 n, String x) {
    return n.child.accept(this, x);
  }
}

class V6 extends Visitor {
  int spare = 0;

  @override
  int visit0(N0 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit1(N1 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit2(N2 n, int x) {
    final r = n.child.accept(this, x);
    sink(6, r);
    sink(19, spare);
    return source(6);
  }

  @override
  int visit3(N3 n, int x) {
    return n.child.accept(this, x);
  }
}

class S_V6 extends S_Visitor {
  String spare = '';

  @override
  String visit0(S_N0 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit1(S_N1 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit2(S_N2 n, String x) {
    final r = n.child.accept(this, x);
    sinkString(6, r);
    sinkString(19, spare);
    return sourceString(6);
  }

  @override
  String visit3(S_N3 n, String x) {
    return n.child.accept(this, x);
  }
}

class V7 extends Visitor {
  int spare = 0;

  @override
  int visit0(N0 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit1(N1 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit2(N2 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit3(N3 n, int x) {
    final r = n.child.accept(this, x);
    sink(7, r);
    sink(20, spare);
    return r + source(7);
  }
}

class S_V7 extends S_Visitor {
  String spare = '';

  @override
  String visit0(S_N0 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit1(S_N1 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit2(S_N2 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit3(S_N3 n, String x) {
    final r = n.child.accept(this, x);
    sinkString(7, r);
    sinkString(20, spare);
    return r + sourceString(7);
  }
}

class V8 extends Visitor {
  int spare = 0;

  @override
  int visit0(N0 n, int x) {
    final r = n.child.accept(this, x);
    sink(8, r);
    sink(21, spare);
    return r + source(8);
  }

  @override
  int visit1(N1 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit2(N2 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit3(N3 n, int x) {
    return n.child.accept(this, x);
  }
}

class S_V8 extends S_Visitor {
  String spare = '';

  @override
  String visit0(S_N0 n, String x) {
    final r = n.child.accept(this, x);
    sinkString(8, r);
    sinkString(21, spare);
    return r + sourceString(8);
  }

  @override
  String visit1(S_N1 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit2(S_N2 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit3(S_N3 n, String x) {
    return n.child.accept(this, x);
  }
}

class V9 extends Visitor {
  int spare = 0;

  @override
  int visit0(N0 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit1(N1 n, int x) {
    final r = n.child.accept(this, x);
    sink(9, r);
    sink(22, spare);
    return r + source(9);
  }

  @override
  int visit2(N2 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit3(N3 n, int x) {
    return n.child.accept(this, x);
  }
}

class S_V9 extends S_Visitor {
  String spare = '';

  @override
  String visit0(S_N0 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit1(S_N1 n, String x) {
    final r = n.child.accept(this, x);
    sinkString(9, r);
    sinkString(22, spare);
    return r + sourceString(9);
  }

  @override
  String visit2(S_N2 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit3(S_N3 n, String x) {
    return n.child.accept(this, x);
  }
}
