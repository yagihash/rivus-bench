import 'package:rivus_bench_rt/rt.dart';

// closure--chain-local-3: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:5:6 flow_int');
  final v = source();
  final k = 20;
  final u = 30;
  int Function() fin = () {
    p('fixture.dart:10:15 func-lit');
    return v;
  };
  final g = () {
    p('fixture.dart:14:13 func-lit');
    return u;
  };
  final f1 = fin;
  fin = () {
    p('fixture.dart:19:9 func-lit');
    g();
    return f1();
  };
  final f2 = fin;
  fin = () {
    p('fixture.dart:25:9 func-lit');
    g();
    return f2();
  };
  sink(fin());
}

void ctrl_int() {
  p('fixture.dart:33:6 ctrl_int');
  final v = source();
  final k = 20;
  final u = 30;
  int Function() fin = () {
    p('fixture.dart:38:15 func-lit');
    return k;
  };
  final g = () {
    p('fixture.dart:42:13 func-lit');
    return u;
  };
  final f1 = fin;
  fin = () {
    p('fixture.dart:47:9 func-lit');
    g();
    return f1();
  };
  final f2 = fin;
  fin = () {
    p('fixture.dart:53:9 func-lit');
    g();
    return f2();
  };
  sink(fin());
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  final u = 'c30';
  String Function() fin = () {
    p('fixture.dart:66:18 func-lit');
    return v;
  };
  final g = () {
    p('fixture.dart:70:13 func-lit');
    return u;
  };
  final f1 = fin;
  fin = () {
    p('fixture.dart:75:9 func-lit');
    g();
    return f1();
  };
  final f2 = fin;
  fin = () {
    p('fixture.dart:81:9 func-lit');
    g();
    return f2();
  };
  sinkString(fin());
}

void ctrl_string() {
  p('fixture.dart:89:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  final u = 'c30';
  String Function() fin = () {
    p('fixture.dart:94:18 func-lit');
    return k;
  };
  final g = () {
    p('fixture.dart:98:13 func-lit');
    return u;
  };
  final f1 = fin;
  fin = () {
    p('fixture.dart:103:9 func-lit');
    g();
    return f1();
  };
  final f2 = fin;
  fin = () {
    p('fixture.dart:109:9 func-lit');
    g();
    return f2();
  };
  sinkString(fin());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
