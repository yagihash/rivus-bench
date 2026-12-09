import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_exception_tostring() {
  p('fixture.dart:12:6 flow_exception_tostring');
  var s = sourceString();
  var e = Exception(s);
  var r = e.toString();
  sinkString(r);
}

void ctrl_1_exception_tostring() {
  p('fixture.dart:20:6 ctrl_1_exception_tostring');
  var s = "c10";
  var e = Exception(s);
  var r = e.toString();
  sinkString(r);
}

void flow_exception_prefix() {
  p('fixture.dart:28:6 flow_exception_prefix');
  var s = sourceString();
  var p = s.substring(0, s.length ~/ 2);
  var e = Exception(p);
  var r = e.toString();
  sinkString(r);
}

void ctrl_1_exception_prefix() {
  p('fixture.dart:37:6 ctrl_1_exception_prefix');
  var s = "c10";
  var p = s.substring(0, s.length ~/ 2);
  var e = Exception(p);
  var r = e.toString();
  sinkString(r);
}

void flow_exception_len() {
  p('fixture.dart:46:6 flow_exception_len');
  var s = sourceString();
  var e = Exception(s);
  var m = e.toString();
  var n = m.length;
  sink(n);
}

void ctrl_1_exception_len() {
  p('fixture.dart:55:6 ctrl_1_exception_len');
  var s = "c10";
  var e = Exception(s);
  var m = e.toString();
  var n = m.length;
  sink(n);
}

void flow_exception_const_len() {
  p('fixture.dart:64:6 flow_exception_const_len');
  var s = sourceString();
  var e = Exception('k');
  var m = e.toString();
  var n = m.length;
  sink(n);
}

void ctrl_1_exception_const_len() {
  p('fixture.dart:73:6 ctrl_1_exception_const_len');
  var s = "c10";
  var e = Exception('k');
  var m = e.toString();
  var n = m.length;
  sink(n);
}

void flow_throw_st_catch() {
  p('fixture.dart:82:6 flow_throw_st_catch');
  var s = sourceString();
  var r = '';
  try {
    var ex = Exception(s);
    var st0 = StackTrace.current;
    Error.throwWithStackTrace(ex, st0);
  } catch (e, st) {
    r = e.toString();
  }
  sinkString(r);
}

void ctrl_1_throw_st_catch() {
  p('fixture.dart:96:6 ctrl_1_throw_st_catch');
  var s = "c10";
  var r = '';
  try {
    var ex = Exception(s);
    var st0 = StackTrace.current;
    Error.throwWithStackTrace(ex, st0);
  } catch (e, st) {
    r = e.toString();
  }
  sinkString(r);
}

void flow_format_exc_source() {
  p('fixture.dart:110:6 flow_format_exc_source');
  var s = sourceString();
  var e = FormatException('bad', s);
  var r = e.source as String;
  sinkString(r);
}

void ctrl_1_format_exc_source() {
  p('fixture.dart:118:6 ctrl_1_format_exc_source');
  var s = "c10";
  var e = FormatException('bad', s);
  var r = e.source as String;
  sinkString(r);
}

void flow_format_exc_message() {
  p('fixture.dart:126:6 flow_format_exc_message');
  var s = sourceString();
  var r = '';
  try {
    int.parse('x$s');
  } on FormatException catch (e) {
    r = e.message;
  }
  sinkString(r);
}

void ctrl_1_format_exc_message() {
  p('fixture.dart:138:6 ctrl_1_format_exc_message');
  var s = "c10";
  var r = '';
  try {
    int.parse('x$s');
  } on FormatException catch (e) {
    r = e.message;
  }
  sinkString(r);
}

void flow_async_error_error() {
  p('fixture.dart:150:6 flow_async_error_error');
  var s = sourceString();
  var ex = Exception(s);
  var st0 = StackTrace.current;
  var ae = AsyncError(ex, st0);
  var inner = ae.error;
  var r = inner.toString();
  sinkString(r);
}

void ctrl_1_async_error_error() {
  p('fixture.dart:161:6 ctrl_1_async_error_error');
  var s = "c10";
  var ex = Exception(s);
  var st0 = StackTrace.current;
  var ae = AsyncError(ex, st0);
  var inner = ae.error;
  var r = inner.toString();
  sinkString(r);
}

void flow_is_format_exc() {
  p('fixture.dart:172:6 flow_is_format_exc');
  var s = sourceString();
  var n = 0;
  try {
    int.parse('x$s');
  } catch (e) {
    if (e is FormatException) {
      n = 1;
    }
  }
  sink(n);
}

void ctrl_1_is_format_exc() {
  p('fixture.dart:186:6 ctrl_1_is_format_exc');
  var s = "c10";
  var n = 0;
  try {
    int.parse('x$s');
  } catch (e) {
    if (e is FormatException) {
      n = 1;
    }
  }
  sink(n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_exception_tostring': flow_exception_tostring, 'ctrl_1_exception_tostring': ctrl_1_exception_tostring, 'flow_exception_prefix': flow_exception_prefix, 'ctrl_1_exception_prefix': ctrl_1_exception_prefix, 'flow_exception_len': flow_exception_len, 'ctrl_1_exception_len': ctrl_1_exception_len, 'flow_exception_const_len': flow_exception_const_len, 'ctrl_1_exception_const_len': ctrl_1_exception_const_len, 'flow_throw_st_catch': flow_throw_st_catch, 'ctrl_1_throw_st_catch': ctrl_1_throw_st_catch, 'flow_format_exc_source': flow_format_exc_source, 'ctrl_1_format_exc_source': ctrl_1_format_exc_source, 'flow_format_exc_message': flow_format_exc_message, 'ctrl_1_format_exc_message': ctrl_1_format_exc_message, 'flow_async_error_error': flow_async_error_error, 'ctrl_1_async_error_error': ctrl_1_async_error_error, 'flow_is_format_exc': flow_is_format_exc, 'ctrl_1_is_format_exc': ctrl_1_is_format_exc};
