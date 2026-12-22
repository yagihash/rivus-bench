import 'package:rivus_bench_rt/rt.dart';
import 'dart:io';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_to_upper_case() {
  p('fixture.dart:12:6 flow_to_upper_case');
  var s = sourceString();
  var r = s.toUpperCase();
  sinkString(r);
}

void ctrl_1_to_upper_case() {
  p('fixture.dart:19:6 ctrl_1_to_upper_case');
  var s = "c10";
  var r = s.toUpperCase();
  sinkString(r);
}

void flow_to_lower_case() {
  p('fixture.dart:26:6 flow_to_lower_case');
  var s = sourceString();
  var r = s.toLowerCase();
  sinkString(r);
}

void ctrl_1_to_lower_case() {
  p('fixture.dart:33:6 ctrl_1_to_lower_case');
  var s = "c10";
  var r = s.toLowerCase();
  sinkString(r);
}

void flow_trim() {
  p('fixture.dart:40:6 flow_trim');
  var s = sourceString();
  var r = s.trim();
  sinkString(r);
}

void ctrl_1_trim() {
  p('fixture.dart:47:6 ctrl_1_trim');
  var s = "c10";
  var r = s.trim();
  sinkString(r);
}

void flow_substring() {
  p('fixture.dart:54:6 flow_substring');
  var s = sourceString();
  var r = s.substring(0, s.length ~/ 2);
  sinkString(r);
}

void ctrl_1_substring() {
  p('fixture.dart:61:6 ctrl_1_substring');
  var s = "c10";
  var r = s.substring(0, s.length ~/ 2);
  sinkString(r);
}

void flow_replace_all_s() {
  p('fixture.dart:68:6 flow_replace_all_s');
  var s = sourceString();
  var r = s.replaceAll('r', 'R');
  sinkString(r);
}

void ctrl_1_replace_all_s() {
  p('fixture.dart:75:6 ctrl_1_replace_all_s');
  var s = "c10";
  var r = s.replaceAll('r', 'R');
  sinkString(r);
}

void flow_replace_all_new() {
  p('fixture.dart:82:6 flow_replace_all_new');
  var s = sourceString();
  var r = 'abc'.replaceAll('b', s);
  sinkString(r);
}

void ctrl_1_replace_all_new() {
  p('fixture.dart:89:6 ctrl_1_replace_all_new');
  var s = "c10";
  var r = 'abc'.replaceAll('b', s);
  sinkString(r);
}

void flow_replace_all_old() {
  p('fixture.dart:96:6 flow_replace_all_old');
  var s = sourceString();
  var r = 'abc'.replaceAll(s, 'x');
  sinkString(r);
}

void ctrl_1_replace_all_old() {
  p('fixture.dart:103:6 ctrl_1_replace_all_old');
  var s = "c10";
  var r = 'abc'.replaceAll(s, 'x');
  sinkString(r);
}

void flow_split() {
  p('fixture.dart:110:6 flow_split');
  var s = sourceString();
  var r = s.split('-').first;
  sinkString(r);
}

void ctrl_1_split() {
  p('fixture.dart:117:6 ctrl_1_split');
  var s = "c10";
  var r = s.split('-').first;
  sinkString(r);
}

void flow_join_elem() {
  p('fixture.dart:124:6 flow_join_elem');
  var s = sourceString();
  var r = [s].join(',');
  sinkString(r);
}

void ctrl_1_join_elem() {
  p('fixture.dart:131:6 ctrl_1_join_elem');
  var s = "c10";
  var r = [s].join(',');
  sinkString(r);
}

void flow_join_sep() {
  p('fixture.dart:138:6 flow_join_sep');
  var s = sourceString();
  var r = ['a'].join(s);
  sinkString(r);
}

void ctrl_1_join_sep() {
  p('fixture.dart:145:6 ctrl_1_join_sep');
  var s = "c10";
  var r = ['a'].join(s);
  sinkString(r);
}

void flow_pad_left() {
  p('fixture.dart:152:6 flow_pad_left');
  var s = sourceString();
  var r = s.padLeft(20);
  sinkString(r);
}

void ctrl_1_pad_left() {
  p('fixture.dart:159:6 ctrl_1_pad_left');
  var s = "c10";
  var r = s.padLeft(20);
  sinkString(r);
}

void flow_repeat() {
  p('fixture.dart:166:6 flow_repeat');
  var s = sourceString();
  var r = s * 20;
  sinkString(r);
}

void ctrl_1_repeat() {
  p('fixture.dart:173:6 ctrl_1_repeat');
  var s = "c10";
  var r = s * 20;
  sinkString(r);
}

void flow_starts_with() {
  p('fixture.dart:180:6 flow_starts_with');
  var s = sourceString();
  var n = 0;
  if (s.startsWith('src')) {
    n = 1;
  }
  sink(n);
}

void ctrl_1_starts_with() {
  p('fixture.dart:190:6 ctrl_1_starts_with');
  var s = "c10";
  var n = 0;
  if (s.startsWith('src')) {
    n = 1;
  }
  sink(n);
}

void flow_index_of() {
  p('fixture.dart:200:6 flow_index_of');
  var s = sourceString();
  var n = s.indexOf('1');
  sink(n);
}

void ctrl_1_index_of() {
  p('fixture.dart:207:6 ctrl_1_index_of');
  var s = "c10";
  var n = s.indexOf('1');
  sink(n);
}

void flow_length() {
  p('fixture.dart:214:6 flow_length');
  var s = sourceString();
  var n = s.length;
  sink(n);
}

void ctrl_1_length() {
  p('fixture.dart:221:6 ctrl_1_length');
  var s = "c10";
  var n = s.length;
  sink(n);
}

void flow_create_temp_prefix() {
  p('fixture.dart:228:6 flow_create_temp_prefix');
  var s = sourceString();
  var d = Directory.systemTemp.createTempSync(s);
  var q = d.path;
  d.deleteSync();
  var i = q.lastIndexOf('/');
  var b = q.substring(i + 1);
  // Directory.createTempSync appends 6 random characters to the prefix; cut them off, or the sink differs in every run
  if (b.length != s.length + 6) {
    throw StateError('Directory.createTempSync: the name is not <prefix> + 6 characters any more: $b');
  }
  var r = b.substring(0, b.length - 6);
  sinkString(r);
}

void ctrl_1_create_temp_prefix() {
  p('fixture.dart:244:6 ctrl_1_create_temp_prefix');
  var s = "c10";
  var d = Directory.systemTemp.createTempSync(s);
  var q = d.path;
  d.deleteSync();
  var i = q.lastIndexOf('/');
  var b = q.substring(i + 1);
  // Directory.createTempSync appends 6 random characters to the prefix; cut them off, or the sink differs in every run
  if (b.length != s.length + 6) {
    throw StateError('Directory.createTempSync: the name is not <prefix> + 6 characters any more: $b');
  }
  var r = b.substring(0, b.length - 6);
  sinkString(r);
}

void flow_create_temp_contents() {
  p('fixture.dart:260:6 flow_create_temp_contents');
  var s = sourceString();
  var d = Directory.systemTemp.createTempSync('f');
  var f = File('${d.path}/a.txt');
  f.writeAsStringSync(s);
  var q = d.path;
  d.deleteSync(recursive: true);
  var i = q.lastIndexOf('/');
  var b = q.substring(i + 1);
  // Directory.createTempSync appends 6 random characters to the prefix; cut them off, or the sink differs in every run
  if (b.length != 7) {
    throw StateError('Directory.createTempSync: the name is not f + 6 characters any more: $b');
  }
  var r = b.substring(0, b.length - 6);
  sinkString(r);
}

void ctrl_1_create_temp_contents() {
  p('fixture.dart:278:6 ctrl_1_create_temp_contents');
  var s = "c10";
  var d = Directory.systemTemp.createTempSync('f');
  var f = File('${d.path}/a.txt');
  f.writeAsStringSync(s);
  var q = d.path;
  d.deleteSync(recursive: true);
  var i = q.lastIndexOf('/');
  var b = q.substring(i + 1);
  // Directory.createTempSync appends 6 random characters to the prefix; cut them off, or the sink differs in every run
  if (b.length != 7) {
    throw StateError('Directory.createTempSync: the name is not f + 6 characters any more: $b');
  }
  var r = b.substring(0, b.length - 6);
  sinkString(r);
}

void flow_file_path_name() {
  p('fixture.dart:296:6 flow_file_path_name');
  var s = sourceString();
  var d = Directory.systemTemp.createTempSync('f');
  var f = File('${d.path}/n_$s');
  f.writeAsStringSync('x');
  var q = f.path;
  d.deleteSync(recursive: true);
  var i = q.lastIndexOf('/');
  var r = q.substring(i + 3);
  sinkString(r);
}

void ctrl_1_file_path_name() {
  p('fixture.dart:309:6 ctrl_1_file_path_name');
  var s = "c10";
  var d = Directory.systemTemp.createTempSync('f');
  var f = File('${d.path}/n_$s');
  f.writeAsStringSync('x');
  var q = f.path;
  d.deleteSync(recursive: true);
  var i = q.lastIndexOf('/');
  var r = q.substring(i + 3);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_upper_case': flow_to_upper_case, 'ctrl_1_to_upper_case': ctrl_1_to_upper_case, 'flow_to_lower_case': flow_to_lower_case, 'ctrl_1_to_lower_case': ctrl_1_to_lower_case, 'flow_trim': flow_trim, 'ctrl_1_trim': ctrl_1_trim, 'flow_substring': flow_substring, 'ctrl_1_substring': ctrl_1_substring, 'flow_replace_all_s': flow_replace_all_s, 'ctrl_1_replace_all_s': ctrl_1_replace_all_s, 'flow_replace_all_new': flow_replace_all_new, 'ctrl_1_replace_all_new': ctrl_1_replace_all_new, 'flow_replace_all_old': flow_replace_all_old, 'ctrl_1_replace_all_old': ctrl_1_replace_all_old, 'flow_split': flow_split, 'ctrl_1_split': ctrl_1_split, 'flow_join_elem': flow_join_elem, 'ctrl_1_join_elem': ctrl_1_join_elem, 'flow_join_sep': flow_join_sep, 'ctrl_1_join_sep': ctrl_1_join_sep, 'flow_pad_left': flow_pad_left, 'ctrl_1_pad_left': ctrl_1_pad_left, 'flow_repeat': flow_repeat, 'ctrl_1_repeat': ctrl_1_repeat, 'flow_starts_with': flow_starts_with, 'ctrl_1_starts_with': ctrl_1_starts_with, 'flow_index_of': flow_index_of, 'ctrl_1_index_of': ctrl_1_index_of, 'flow_length': flow_length, 'ctrl_1_length': ctrl_1_length, 'flow_create_temp_prefix': flow_create_temp_prefix, 'ctrl_1_create_temp_prefix': ctrl_1_create_temp_prefix, 'flow_create_temp_contents': flow_create_temp_contents, 'ctrl_1_create_temp_contents': ctrl_1_create_temp_contents, 'flow_file_path_name': flow_file_path_name, 'ctrl_1_file_path_name': ctrl_1_file_path_name};
