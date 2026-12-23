import '../wraplib.dart';

int wrap5(int Function() f) => wrap4(() => f());

String s_wrap5(String Function() f) => s_wrap4(() => f());

int wrap6(int Function() f) => wrap5(() => f());

String s_wrap6(String Function() f) => s_wrap5(() => f());

int wrap7(int Function() f) => wrap6(() => f());

String s_wrap7(String Function() f) => s_wrap6(() => f());

int wrap8(int Function() f) => wrap7(() => f());

String s_wrap8(String Function() f) => s_wrap7(() => f());

int wrap9(int Function() f) => wrap8(() => f());

String s_wrap9(String Function() f) => s_wrap8(() => f());
