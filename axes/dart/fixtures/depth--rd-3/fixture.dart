import 'package:rivus_bench_rt/rt.dart';

// depth--rd-3: for each type a flow function and its control, which differs from it in one line.

class FileInt {
  final int id;
  final int other;
  FileInt(this.id, this.other);
}

class FsInt {
  final List<FileInt> files;
  FsInt(this.files);
}

void flow_int() {
  p('fixture.dart:16:6 flow_int');
  final v = source();
  final f = FsInt([FileInt(v, 20)]);
  sink(f.files[0].id);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final v = source();
  final f = FsInt([FileInt(v, 20)]);
  sink(f.files[0].other);
}

class FileString {
  final String id;
  final String other;
  FileString(this.id, this.other);
}

class FsString {
  final List<FileString> files;
  FsString(this.files);
}

void flow_string() {
  p('fixture.dart:41:6 flow_string');
  final v = sourceString();
  final f = FsString([FileString(v, 'c20')]);
  sinkString(f.files[0].id);
}

void ctrl_string() {
  p('fixture.dart:48:6 ctrl_string');
  final v = sourceString();
  final f = FsString([FileString(v, 'c20')]);
  sinkString(f.files[0].other);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
