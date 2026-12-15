import 'package:rivus_bench_rt/rt.dart';

// depth--rd-4: for each type a flow function and its control, which differs from it in one line.

class ContentInt {
  final int id;
  final int other;
  ContentInt(this.id, this.other);
}

class FileInt {
  final ContentInt content;
  FileInt(this.content);
}

class FsInt {
  final List<FileInt> files;
  FsInt(this.files);
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final v = source();
  final f = FsInt([FileInt(ContentInt(v, 20))]);
  sink(f.files[0].content.id);
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final v = source();
  final f = FsInt([FileInt(ContentInt(v, 20))]);
  sink(f.files[0].content.other);
}

class ContentString {
  final String id;
  final String other;
  ContentString(this.id, this.other);
}

class FileString {
  final ContentString content;
  FileString(this.content);
}

class FsString {
  final List<FileString> files;
  FsString(this.files);
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final v = sourceString();
  final f = FsString([FileString(ContentString(v, 'c20'))]);
  sinkString(f.files[0].content.id);
}

void ctrl_string() {
  p('fixture.dart:58:6 ctrl_string');
  final v = sourceString();
  final f = FsString([FileString(ContentString(v, 'c20'))]);
  sinkString(f.files[0].content.other);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
