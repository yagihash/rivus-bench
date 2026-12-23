import '../wraplib.dart';

int wrap10(int Function() f) => wrap9(() => f());

String s_wrap10(String Function() f) => s_wrap9(() => f());

int wrap11(int Function() f) => wrap10(() => f());

String s_wrap11(String Function() f) => s_wrap10(() => f());

int wrap12(int Function() f) => wrap11(() => f());

String s_wrap12(String Function() f) => s_wrap11(() => f());
