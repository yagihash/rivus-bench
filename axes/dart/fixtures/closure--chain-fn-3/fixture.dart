import 'package:rivus_bench_rt/rt.dart';

// closure--chain-fn-3: for each type a flow function and its control, which differs from it in one line.

class FinInt {
  int Function() f;
  FinInt(this.f);
}

void chainInt(FinInt s, int Function() g) {
  p('fixture.dart:10:6 chainInt');
  final f = s.f;
  s.f = () {
    p('fixture.dart:13:9 func-lit');
    g();
    return f();
  };
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  final v = source();
  final k = 20;
  final u = 30;
  final s = FinInt(() {
    p('fixture.dart:25:20 func-lit');
    return v;
  });
  final g = () {
    p('fixture.dart:29:13 func-lit');
    return u;
  };
  chainInt(s, g);
  chainInt(s, g);
  sink(s.f());
}

void ctrl_int() {
  p('fixture.dart:38:6 ctrl_int');
  final v = source();
  final k = 20;
  final u = 30;
  final s = FinInt(() {
    p('fixture.dart:43:20 func-lit');
    return k;
  });
  final g = () {
    p('fixture.dart:47:13 func-lit');
    return u;
  };
  chainInt(s, g);
  chainInt(s, g);
  sink(s.f());
}

class FinString {
  String Function() f;
  FinString(this.f);
}

void chainString(FinString s, String Function() g) {
  p('fixture.dart:61:6 chainString');
  final f = s.f;
  s.f = () {
    p('fixture.dart:64:9 func-lit');
    g();
    return f();
  };
}

void flow_string() {
  p('fixture.dart:71:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  final u = 'c30';
  final s = FinString(() {
    p('fixture.dart:76:23 func-lit');
    return v;
  });
  final g = () {
    p('fixture.dart:80:13 func-lit');
    return u;
  };
  chainString(s, g);
  chainString(s, g);
  sinkString(s.f());
}

void ctrl_string() {
  p('fixture.dart:89:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  final u = 'c30';
  final s = FinString(() {
    p('fixture.dart:94:23 func-lit');
    return k;
  });
  final g = () {
    p('fixture.dart:98:13 func-lit');
    return u;
  };
  chainString(s, g);
  chainString(s, g);
  sinkString(s.f());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
