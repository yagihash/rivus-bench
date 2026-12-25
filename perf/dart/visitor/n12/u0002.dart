import 'bench.dart';
import 'nodes.dart';

class V10 extends Visitor {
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
    sink(10, r);
    sink(23, spare);
    return r + source(10);
  }

  @override
  int visit3(N3 n, int x) {
    return n.child.accept(this, x);
  }
}

class S_V10 extends S_Visitor {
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
    sinkString(10, r);
    sinkString(23, spare);
    return r + sourceString(10);
  }

  @override
  String visit3(S_N3 n, String x) {
    return n.child.accept(this, x);
  }
}

class V11 extends Visitor {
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
    sink(11, r);
    sink(24, spare);
    return source(11);
  }
}

class S_V11 extends S_Visitor {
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
    sinkString(11, r);
    sinkString(24, spare);
    return sourceString(11);
  }
}
