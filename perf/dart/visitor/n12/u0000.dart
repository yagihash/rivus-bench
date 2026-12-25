import 'bench.dart';
import 'nodes.dart';

class V0 extends Visitor {
  int spare = 0;

  @override
  int visit0(N0 n, int x) {
    final r = n.child.accept(this, x);
    sink(0, r);
    sink(13, spare);
    return r + source(0);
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

class S_V0 extends S_Visitor {
  String spare = '';

  @override
  String visit0(S_N0 n, String x) {
    final r = n.child.accept(this, x);
    sinkString(0, r);
    sinkString(13, spare);
    return r + sourceString(0);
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

class V1 extends Visitor {
  int spare = 0;

  @override
  int visit0(N0 n, int x) {
    return n.child.accept(this, x);
  }

  @override
  int visit1(N1 n, int x) {
    final r = n.child.accept(this, x);
    sink(1, r);
    sink(14, spare);
    return source(1);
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

class S_V1 extends S_Visitor {
  String spare = '';

  @override
  String visit0(S_N0 n, String x) {
    return n.child.accept(this, x);
  }

  @override
  String visit1(S_N1 n, String x) {
    final r = n.child.accept(this, x);
    sinkString(1, r);
    sinkString(14, spare);
    return sourceString(1);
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

class V2 extends Visitor {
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
    sink(2, r);
    sink(15, spare);
    return r + source(2);
  }

  @override
  int visit3(N3 n, int x) {
    return n.child.accept(this, x);
  }
}

class S_V2 extends S_Visitor {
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
    sinkString(2, r);
    sinkString(15, spare);
    return r + sourceString(2);
  }

  @override
  String visit3(S_N3 n, String x) {
    return n.child.accept(this, x);
  }
}

class V3 extends Visitor {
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
    sink(3, r);
    sink(16, spare);
    return r + source(3);
  }
}

class S_V3 extends S_Visitor {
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
    sinkString(3, r);
    sinkString(16, spare);
    return r + sourceString(3);
  }
}

class V4 extends Visitor {
  int spare = 0;

  @override
  int visit0(N0 n, int x) {
    final r = n.child.accept(this, x);
    sink(4, r);
    sink(17, spare);
    return r + source(4);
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

class S_V4 extends S_Visitor {
  String spare = '';

  @override
  String visit0(S_N0 n, String x) {
    final r = n.child.accept(this, x);
    sinkString(4, r);
    sinkString(17, spare);
    return r + sourceString(4);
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
