import 'package:rivus_bench_rt/rt.dart';

// bystander--text: for each type a flow function and its control, which differs from it in one line.

class IdleInt implements StringSink {
  @override
  void write(Object? o) {
    p('fixture.dart:7:8 IdleInt.write');
  }

  @override
  void writeAll(Iterable<dynamic> os, [String separator = '']) {
    p('fixture.dart:12:8 IdleInt.writeAll');
  }

  @override
  void writeCharCode(int c) {
    p('fixture.dart:17:8 IdleInt.writeCharCode');
  }

  @override
  void writeln([Object? o = '']) {
    p('fixture.dart:22:8 IdleInt.writeln');
  }
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final b = StringBuffer();
  final c = StringBuffer();
  b.write(source());
  c.write(20);
  final got = b.toString();
  sink((int == int ? int.parse(got) : got) as int);
}

void ctrl_int() {
  p('fixture.dart:37:6 ctrl_int');
  final b = StringBuffer();
  final c = StringBuffer();
  b.write(source());
  c.write(20);
  final got = c.toString();
  sink((int == int ? int.parse(got) : got) as int);
}

class IdleString implements StringSink {
  @override
  void write(Object? o) {
    p('fixture.dart:49:8 IdleString.write');
  }

  @override
  void writeAll(Iterable<dynamic> os, [String separator = '']) {
    p('fixture.dart:54:8 IdleString.writeAll');
  }

  @override
  void writeCharCode(int c) {
    p('fixture.dart:59:8 IdleString.writeCharCode');
  }

  @override
  void writeln([Object? o = '']) {
    p('fixture.dart:64:8 IdleString.writeln');
  }
}

void flow_string() {
  p('fixture.dart:69:6 flow_string');
  final b = StringBuffer();
  final c = StringBuffer();
  b.write(sourceString());
  c.write('c20');
  final got = b.toString();
  sinkString((String == int ? int.parse(got) : got) as String);
}

void ctrl_string() {
  p('fixture.dart:79:6 ctrl_string');
  final b = StringBuffer();
  final c = StringBuffer();
  b.write(sourceString());
  c.write('c20');
  final got = c.toString();
  sinkString((String == int ? int.parse(got) : got) as String);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
