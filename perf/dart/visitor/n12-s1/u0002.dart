import 'bench.dart';
import 'nodes.dart';

class V10 extends Visitor {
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
    if (t != 10) {
      return r;
    }
    sink(10, r);
    sink(23, spare);
    return r + source(10);
  }

  @override
  int visit3(N3 n, int x, int t) {
    return n.child.accept(next, x, t);
  }
}

class S_V10 extends S_Visitor {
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
    if (t != 10) {
      return r;
    }
    sinkString(10, r);
    sinkString(23, spare);
    return r + sourceString(10);
  }

  @override
  String visit3(S_N3 n, String x, int t) {
    return n.child.accept(next, x, t);
  }
}

class V11 extends Visitor {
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
    if (t != 11) {
      return r;
    }
    sink(11, r);
    sink(24, spare);
    return source(11);
  }
}

class S_V11 extends S_Visitor {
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
    if (t != 11) {
      return r;
    }
    sinkString(11, r);
    sinkString(24, spare);
    return sourceString(11);
  }
}
