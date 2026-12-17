import 'package:rivus_bench_rt/rt.dart';

// closure--chain-2: for each type a flow function and its control, which differs from it in one line.

class FinInt {
  int Function() f;
  FinInt(this.f);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final v = source();
  final k = 20;
  final u = 30;
  final s = FinInt(() {
    p('fixture.dart:15:20 func-lit');
    return v;
  });
  final g = () {
    p('fixture.dart:19:13 func-lit');
    return u;
  };
  final f1 = s.f;
  s.f = () {
    p('fixture.dart:24:9 func-lit');
    g();
    return f1();
  };
  sink(s.f());
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final v = source();
  final k = 20;
  final u = 30;
  final s = FinInt(() {
    p('fixture.dart:37:20 func-lit');
    return k;
  });
  final g = () {
    p('fixture.dart:41:13 func-lit');
    return u;
  };
  final f1 = s.f;
  s.f = () {
    p('fixture.dart:46:9 func-lit');
    g();
    return f1();
  };
  sink(s.f());
}

class FinString {
  String Function() f;
  FinString(this.f);
}

void flow_string() {
  p('fixture.dart:59:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  final u = 'c30';
  final s = FinString(() {
    p('fixture.dart:64:23 func-lit');
    return v;
  });
  final g = () {
    p('fixture.dart:68:13 func-lit');
    return u;
  };
  final f1 = s.f;
  s.f = () {
    p('fixture.dart:73:9 func-lit');
    g();
    return f1();
  };
  sinkString(s.f());
}

void ctrl_string() {
  p('fixture.dart:81:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  final u = 'c30';
  final s = FinString(() {
    p('fixture.dart:86:23 func-lit');
    return k;
  });
  final g = () {
    p('fixture.dart:90:13 func-lit');
    return u;
  };
  final f1 = s.f;
  s.f = () {
    p('fixture.dart:95:9 func-lit');
    g();
    return f1();
  };
  sinkString(s.f());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
