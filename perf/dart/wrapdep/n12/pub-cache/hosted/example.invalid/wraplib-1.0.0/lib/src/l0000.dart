import '../wraplib.dart';

int wrap0(int Function() f) => f();

String s_wrap0(String Function() f) => f();

int wrap1(int Function() f) => wrap0(() => f());

String s_wrap1(String Function() f) => s_wrap0(() => f());

int wrap2(int Function() f) => wrap1(() => f());

String s_wrap2(String Function() f) => s_wrap1(() => f());

int wrap3(int Function() f) => wrap2(() => f());

String s_wrap3(String Function() f) => s_wrap2(() => f());

int wrap4(int Function() f) => wrap3(() => f());

String s_wrap4(String Function() f) => s_wrap3(() => f());
