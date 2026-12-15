import 'package:rivus_bench_rt/rt.dart';

// depth--rd-5: for each type a flow function and its control, which differs from it in one line.

class ContentInt {
  final List<int> ids;
  ContentInt(this.ids);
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
  p('fixture.dart:20:6 flow_int');
  final v = source();
  final f = FsInt([FileInt(ContentInt([v, 20]))]);
  sink(f.files[0].content.ids[0]);
}

void ctrl_int() {
  p('fixture.dart:27:6 ctrl_int');
  final v = source();
  final f = FsInt([FileInt(ContentInt([v, 20]))]);
  sink(f.files[0].content.ids[1]);
}

class ContentString {
  final List<String> ids;
  ContentString(this.ids);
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
  p('fixture.dart:49:6 flow_string');
  final v = sourceString();
  final f = FsString([FileString(ContentString([v, 'c20']))]);
  sinkString(f.files[0].content.ids[0]);
}

void ctrl_string() {
  p('fixture.dart:56:6 ctrl_string');
  final v = sourceString();
  final f = FsString([FileString(ContentString([v, 'c20']))]);
  sinkString(f.files[0].content.ids[1]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
